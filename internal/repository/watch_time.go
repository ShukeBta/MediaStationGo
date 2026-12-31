package repository

import (
	"context"
	"math/bits"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ShukeBta/MediaStationGo/internal/model"
)

// RecordWatchInterval merges overlapping reports atomically, including across
// devices. Only completed wall-clock seconds in [start,end) are counted.
func (r *UserDeviceRepository) RecordWatchInterval(ctx context.Context, userID string, start, end time.Time) error {
	if userID == "" || !end.After(start) || end.Sub(start) > time.Minute {
		return nil
	}
	var rows []model.WatchMinute
	for sec := start.Unix(); sec < end.Unix(); {
		minute := sec / 60
		next := min(end.Unix(), (minute+1)*60)
		mask := (int64(1) << (next - sec)) - 1
		rows = append(rows, model.WatchMinute{UserID: userID, Minute: minute, Seconds: mask << (sec % 60)})
		sec = next
	}
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "minute"}},
		DoUpdates: clause.Assignments(map[string]any{"seconds": gorm.Expr("watch_minutes.seconds | excluded.seconds")}),
	}).Create(&rows).Error
}

func (r *UserDeviceRepository) WatchedMillisSince(ctx context.Context, userID string, since time.Time) (int64, error) {
	var rows []model.WatchMinute
	first := since.Unix() / 60
	err := r.db.WithContext(ctx).Model(&model.WatchMinute{}).Select("minute, seconds").
		Where("user_id = ? AND minute >= ?", userID, first).Find(&rows).Error
	if err != nil {
		return 0, err
	}
	var total int64
	for _, row := range rows {
		mask := uint64(row.Seconds)
		if row.Minute == first {
			mask >>= since.Unix() % 60
		}
		total += int64(bits.OnesCount64(mask))
	}
	return total * 1000, nil
}
