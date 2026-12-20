package service

import (
	"testing"
	"time"

	"github.com/ShukeBta/MediaStationGo/internal/model"
)

func TestEmbyResumePageOrdersMixedOffsetsBeforePagingAndDedup(t *testing.T) {
	svc := newTestEmbyService(t)
	user := seedResumeRowFixtures(t, svc)
	ctx := t.Context()
	instant := time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)
	west := time.FixedZone("PST", -8*60*60)
	east := time.FixedZone("CST", 8*60*60)
	// a wins by a nanosecond; b and c represent the very same watch instant,
	// so b wins by update time. Local-clock text order gives c, b, a.
	for _, row := range []struct {
		id      string
		watched time.Time
		updated time.Time
	}{
		{"resume-a", instant.Add(time.Nanosecond).In(west), instant},
		{"resume-b", instant, instant.Add(time.Second).In(west)},
		{"resume-c", instant.In(east), instant.In(east)},
	} {
		err := svc.repo.DB.Model(&model.PlaybackHistory{}).
			Where("user_id = ? AND media_id = ?", user.ID, row.id).
			UpdateColumns(map[string]any{"id": "row-" + row.id, "watched_at": row.watched, "updated_at": row.updated}).Error
		if err != nil {
			t.Fatal(err)
		}
	}
	assertPage := func(start, total int, want ...string) {
		t.Helper()
		page, err := svc.ResumeItemsPage(ctx, user.ID, start, len(want))
		if err != nil {
			t.Fatal(err)
		}
		items := page["Items"].([]map[string]any)
		if page["TotalRecordCount"] != total || len(items) != len(want) {
			t.Fatalf("page start=%d count=%v len=%d, want total=%d len=%d", start, page["TotalRecordCount"], len(items), total, len(want))
		}
		for i, id := range want {
			if items[i]["Id"] != id {
				t.Fatalf("page start=%d item %d=%v, want %s", start, i, items[i]["Id"], id)
			}
		}
	}
	assertPage(0, 3, "resume-a", "resume-b")
	assertPage(2, 3, "resume-c")

	// Last tie-breaker: equal watch and update instants, descending row ID.
	if err := svc.repo.DB.Model(&model.PlaybackHistory{}).Where("user_id = ? AND media_id = ?", user.ID, "resume-b").
		UpdateColumn("updated_at", instant.In(west)).Error; err != nil {
		t.Fatal(err)
	}
	assertPage(1, 3, "resume-c", "resume-b")

	// A later completed row removes c instead of reviving stale progress,
	// even when the completed row has an earlier-looking wall clock.
	if err := svc.repo.DB.Create(&model.PlaybackHistory{
		Base: model.Base{ID: "later-c"}, UserID: user.ID, MediaID: "resume-c",
		WatchedAt: instant.Add(time.Hour).In(west), PositionMs: 1_200_000, DurationMs: 1_200_000, Completed: true,
	}).Error; err != nil {
		t.Fatal(err)
	}
	assertPage(0, 2, "resume-a", "resume-b")
}
