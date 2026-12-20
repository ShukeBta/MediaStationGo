package service

import (
	"context"
	"slices"
	"strings"

	"github.com/ShukeBta/MediaStationGo/internal/model"
)

// orderedResumeHistory returns visible-on-resume history newest first.
// Media access rules are applied separately when loading the actual items.
func (e *EmbyService) orderedResumeHistory(ctx context.Context, userID string) ([]model.PlaybackHistory, error) {
	var hist []model.PlaybackHistory
	q := e.repo.DB.WithContext(ctx).
		Where("user_id = ?", userID).
		Where("NOT EXISTS (SELECT 1 FROM user_media_playback_preferences p WHERE p.user_id = ? AND p.media_id = playback_histories.media_id AND p.hidden_from_resume = ? AND p.deleted_at IS NULL)", userID, true)
	sqlite := q.Dialector.Name() == "sqlite"
	if !sqlite {
		q = q.Order("watched_at DESC, updated_at DESC, id DESC")
	}
	if err := q.Find(&hist).Error; err != nil {
		return nil, err
	}
	if sqlite {
		// SQLite stores these timestamps as text, including their original offset.
		// Compare instants, not wall clocks, before duplicate removal or pagination.
		// All candidates are already required for the exact visible-item count.
		slices.SortFunc(hist, func(a, b model.PlaybackHistory) int {
			if c := b.WatchedAt.Compare(a.WatchedAt); c != 0 {
				return c
			}
			if c := b.UpdatedAt.Compare(a.UpdatedAt); c != 0 {
				return c
			}
			return strings.Compare(b.ID, a.ID)
		})
	}
	return hist, nil
}
