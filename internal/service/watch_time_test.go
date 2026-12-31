package service

import (
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/ShukeBta/MediaStationGo/internal/model"
)

func TestEffectiveWatchTime(t *testing.T) {
	ctx := t.Context()
	repos, _ := newBotTestService(t)
	start := time.Date(2026, 1, 1, 0, 0, 55, 0, time.UTC)
	now := start
	s := NewSessionTrackerService(zap.NewNop())
	s.now = func() time.Time { return now }
	c := &Container{Repo: repos, Sessions: s}
	if err := repos.DB.Create(&model.PlaybackHistory{UserID: "u", MediaID: "auto", PositionMs: 7200000, Completed: true, WatchedAt: start}).Error; err != nil {
		t.Fatal(err)
	}
	check := func(since time.Time, want int64) {
		t.Helper()
		got, err := repos.UserDevice.WatchedMillisSince(ctx, "u", since)
		if err != nil || got != want*1000 {
			t.Fatalf("at %v got %d ms, want %d s: %v", now, got, want, err)
		}
	}
	report := func(sec int, session string, pos int64, paused, stopped bool) {
		t.Helper()
		now = start.Add(time.Duration(sec) * time.Second)
		if err := c.RecordWatchTime(ctx, "u", "movie", session, pos*1000, 7200000, paused, stopped); err != nil {
			t.Fatal(err)
		}
	}
	report(0, "a", 900, false, false)
	report(0, "b", 0, false, false)
	check(start, 0)
	report(10, "a", 910, false, false)
	report(10, "a", 910, false, false)
	report(10, "b", 10, false, false)
	check(start, 10)
	check(start.Add(6*time.Second), 4)
	report(11, "a", 3000, false, false)
	report(21, "a", 3010, true, false)
	report(31, "a", 3000, false, false)
	check(start, 10)
	report(41, "a", 3010, false, false)
	report(42, "a", 0, false, false)
	report(52, "a", 10, false, true)
	check(start, 30)
	report(58, "a", 16, false, false)
	report(120, "a", 78, false, false)
	check(start, 30)
	report(130, "a", 98, false, false)
	check(start, 40)
	report(140, "new", 0, false, false)
	report(150, "new", 10, false, false)
	check(start, 50)
}

func TestWatchCleanupUpgradeAndThreshold(t *testing.T) {
	ctx := t.Context()
	repos, _ := newBotTestService(t)
	d := NewDeviceService(zap.NewNop(), repos)
	user := &model.User{Username: "viewer", Role: "user", IsActive: true, PasswordHash: "x"}
	if err := repos.User.Create(ctx, user); err != nil {
		t.Fatal(err)
	}
	cfg := botConfig{AccountCleanupRules: []accountCleanupRule{{Name: "watch", Type: "watch_hours", Enabled: true, WindowDaysMin: 1, WindowDaysMax: 2, MinHours: 0.01}}}
	now := time.Now().UTC()
	for _, v := range []string{"invalid", now.Add(-25 * time.Hour).Format(time.RFC3339Nano)} {
		if err := repos.Setting.Set(ctx, model.WatchTrackingSince, v); err != nil {
			t.Fatal(err)
		}
		if got, err := d.accountCleanupCandidates(ctx, cfg); err == nil || len(got) > 0 {
			t.Fatalf("must suspend cleanup: %v %v", got, err)
		}
	}
	if err := repos.Setting.Set(ctx, model.WatchTrackingSince, now.Add(-72*time.Hour).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if got, err := d.accountCleanupCandidates(ctx, cfg); err != nil || len(got) != 1 {
		t.Fatalf("before playback: %v %v", got, err)
	}
	if err := repos.UserDevice.RecordWatchInterval(ctx, user.ID, now.Add(-36*time.Second), now); err != nil {
		t.Fatal(err)
	}
	if got, err := d.accountCleanupCandidates(ctx, cfg); err != nil || len(got) != 0 {
		t.Fatalf("after playback: %v %v", got, err)
	}
}
