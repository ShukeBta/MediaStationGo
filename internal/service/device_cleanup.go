package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ShukeBta/MediaStationGo/internal/model"
	"github.com/ShukeBta/MediaStationGo/internal/repository"
)

// SweepInactiveUsers is kept for compatibility with the existing scheduler; it
// now delegates to the custom account-cleanup policy.
func (s *DeviceService) SweepInactiveUsers(ctx context.Context) (int, error) {
	return s.SweepAccountCleanup(ctx)
}

// SweepAccountCleanup runs the admin-defined account cleanup policy once.
// Users are kept when they satisfy any enabled keep rule. Users that do not
// meet any enabled rule are deleted.
func (s *DeviceService) SweepAccountCleanup(ctx context.Context) (int, error) {
	cfg := loadBotConfig(ctx, s.repo)
	if !cfg.AccountCleanupEnabled {
		return 0, nil
	}
	candidates, err := s.accountCleanupCandidates(ctx, cfg)
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, candidate := range candidates {
		deleted, binding, err := s.deleteCleanupCandidate(ctx, candidate.UserID)
		if err != nil {
			return removed, fmt.Errorf("已清理 %d 个账号，删除失败: %w", removed, err)
		}
		if !deleted {
			continue
		}
		removed++
		s.log.Warn("account cleanup: deleted account", zap.String("user", candidate.Username), zap.String("details", candidate.Details))
		text := fmt.Sprintf("⛔️ 账号 <b>%s</b> 未满足保号规则，已被清理。\n规则结果：%s\n如需恢复请联系管理员。", candidate.Username, candidate.Details)
		if s.notifyCleanup == nil {
			s.notify(ctx, candidate.UserID, text)
		} else if binding != nil {
			s.notifyCleanup(ctx, *binding, text)
		}
	}
	return removed, nil
}

// Keep device deletion and User.Delete on the same transaction. The binding
// disappears on deletion, so capture it here but send only after commit.
func (s *DeviceService) deleteCleanupCandidate(ctx context.Context, id string) (bool, *model.TelegramBinding, error) {
	var binding *model.TelegramBinding
	deleted := false
	err := s.repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, "id = ?", id).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if !user.IsActive || user.Role == "admin" {
			return nil
		}
		repos := repository.New(tx)
		raw, err := repos.Setting.Get(ctx, SettingProtectedUserIDs)
		if err != nil {
			return err
		}
		if _, protected := parseProtectedUserIDs(raw)[id]; protected {
			return nil
		}
		if s.notifyCleanup != nil {
			var target model.TelegramBinding
			err := tx.Where("user_id = ?", id).First(&target).Error
			if err == nil {
				binding = &target
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		if err := repos.UserDevice.DeleteByUser(ctx, id); err != nil {
			return err
		}
		if err := repos.User.Delete(ctx, id); err != nil {
			return err
		}
		deleted = true
		return nil
	})
	if err != nil {
		return false, nil, err
	}
	return deleted, binding, nil
}

type accountCleanupCandidate struct {
	UserID   string
	Username string
	Details  string
}

func (s *DeviceService) PreviewAccountCleanup(ctx context.Context) ([]accountCleanupCandidate, error) {
	cfg := loadBotConfig(ctx, s.repo)
	if !cfg.AccountCleanupEnabled {
		return nil, nil
	}
	return s.accountCleanupCandidates(ctx, cfg)
}

func (s *DeviceService) accountCleanupCandidates(ctx context.Context, cfg botConfig) ([]accountCleanupCandidate, error) {
	// Do not penalize accounts for time before this installation tracked playback.
	windowDays := 0
	for _, rule := range cfg.AccountCleanupRules {
		if rule.Enabled && rule.Type == "watch_hours" && rule.MinHours > 0 {
			windowDays = max(windowDays, rule.WindowDaysMax)
		}
	}
	if windowDays > 0 {
		raw, err := s.repo.Setting.Get(ctx, model.WatchTrackingSince)
		if err != nil {
			return nil, fmt.Errorf("读取观看统计起点失败: %w", err)
		}
		start, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			return nil, fmt.Errorf("缺少有效的观看统计起点，已暂停清理")
		}
		until := start.AddDate(0, 0, windowDays)
		if time.Now().Before(until) {
			return nil, fmt.Errorf("有效观看统计窗口尚未完整，%s 前暂停清理", until.Local().Format("2006-01-02 15:04"))
		}
	}
	users, err := s.repo.User.List(ctx)
	if err != nil {
		return nil, err
	}
	// Read the protections once. A failed lookup must never mean "unprotected".
	first, err := s.repo.User.FirstAdmin(ctx)
	if err != nil {
		return nil, fmt.Errorf("读取首个管理员失败: %w", err)
	}
	raw, err := s.repo.Setting.Get(ctx, SettingProtectedUserIDs)
	if err != nil {
		return nil, fmt.Errorf("读取账号保护名单失败: %w", err)
	}
	protected := parseProtectedUserIDs(raw)
	candidates := make([]accountCleanupCandidate, 0)
	for i := range users {
		u := &users[i]
		if _, ok := protected[u.ID]; ok || !u.IsActive || u.Role == "admin" || (first != nil && first.ID == u.ID) {
			continue
		}
		keep, details, err := s.userMatchesCleanupPolicy(ctx, u, cfg)
		if err != nil {
			return nil, err
		}
		if keep {
			continue
		}
		candidates = append(candidates, accountCleanupCandidate{
			UserID:   u.ID,
			Username: u.Username,
			Details:  details,
		})
	}
	return candidates, nil
}

// randomWindowDays returns a random integer in [min,max]. The window is
// intentionally non-fixed per the operator's requirement ("随机触发").
func randomWindowDays(min, max int) int {
	if min < 1 {
		min = 1
	}
	if max < min {
		max = min
	}
	if max == min {
		return min
	}
	return min + secureRandomIntn(max-min+1)
}

func (s *DeviceService) userMatchesCleanupPolicy(ctx context.Context, u *model.User, cfg botConfig) (bool, string, error) {
	rules := make([]accountCleanupRule, 0, len(cfg.AccountCleanupRules))
	for _, r := range cfg.AccountCleanupRules {
		if r.Enabled {
			rules = append(rules, r)
		}
	}
	if len(rules) == 0 {
		return true, "无启用规则，跳过", nil
	}
	matches := 0
	parts := make([]string, 0, len(rules))
	for _, r := range rules {
		ok, detail, err := s.userMatchesCleanupRule(ctx, u, r)
		if err != nil {
			return false, "", err
		}
		if ok {
			matches++
			parts = append(parts, "✅ "+detail)
		} else {
			parts = append(parts, "❌ "+detail)
		}
	}
	required := 1
	return matches >= required, fmt.Sprintf("满足 %d/%d 条，需要 %d 条；%s", matches, len(rules), required, strings.Join(parts, "；")), nil
}

func (s *DeviceService) userMatchesCleanupRule(ctx context.Context, u *model.User, r accountCleanupRule) (bool, string, error) {
	switch r.Type {
	case "watch_hours":
		windowDays := randomWindowDays(r.WindowDaysMin, r.WindowDaysMax)
		since := time.Now().Add(-time.Duration(windowDays) * 24 * time.Hour)
		watched, err := s.repo.UserDevice.WatchedMillisSince(ctx, u.ID, since)
		if err != nil {
			return false, "", fmt.Errorf("读取观看时长失败: %w", err)
		}
		hours := float64(watched) / 3600000
		return hours >= r.MinHours, fmt.Sprintf("%s：近 %d 天有效观看 %.1f/%.1f 小时", r.Name, windowDays, hours, r.MinHours), nil
	case "recent_login":
		days := r.WindowDaysMax
		if days < 1 {
			days = r.WindowDaysMin
		}
		cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
		ok := u.LastLoginAt != nil && u.LastLoginAt.After(cutoff)
		if !ok && s.sessions != nil {
			ok = s.sessions.UserRecentlyActive(ctx, u.ID, time.Duration(days)*24*time.Hour)
		}
		return ok, fmt.Sprintf("%s：%d 天内登录", r.Name, days), nil
	case "signin_streak":
		rec, err := s.repo.SignIn.Get(ctx, u.ID)
		if err != nil {
			return false, "", fmt.Errorf("读取签到记录失败: %w", err)
		}
		streak := 0
		if rec != nil {
			streak = rec.StreakDays
		}
		return streak >= r.MinCount, fmt.Sprintf("%s：连续签到 %d/%d 天", r.Name, streak, r.MinCount), nil
	case "account_age_grace":
		days := r.MinCount
		if days < 1 {
			days = r.WindowDaysMax
		}
		ok := u.CreatedAt.After(time.Now().Add(-time.Duration(days) * 24 * time.Hour))
		return ok, fmt.Sprintf("%s：新账号 %d 天宽限", r.Name, days), nil
	default:
		return false, r.Name + "：未知规则", nil
	}
}
