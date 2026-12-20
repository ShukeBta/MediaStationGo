package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ShukeBta/MediaStationGo/internal/model"
)

// ── 容量 / 开注名额 ──────────────────────────────────────────────────────────

// openRegState is the administrator's current Bot registration campaign.
// A zero quota is unlimited; closing registration is a separate control.
type openRegState struct {
	OpenRegOn    bool
	OpenRegLimit int
	OpenRegUsed  int
}

func (c openRegState) remaining() (slots int, limited bool) {
	if !c.OpenRegOn {
		return 0, true
	}
	if c.OpenRegLimit <= 0 {
		return 0, false
	}
	return max(0, c.OpenRegLimit-c.OpenRegUsed), true
}

func (c openRegState) remainingText() string {
	if slots, limited := c.remaining(); limited {
		return fmt.Sprintf("%d 人", slots)
	}
	return "不限"
}

func (c openRegState) statusText() string {
	switch {
	case !c.OpenRegOn:
		return "未开放"
	case c.OpenRegLimit <= 0:
		return "已开放（不限名额）"
	default:
		return fmt.Sprintf("已开放（%d/%d 名额）", c.OpenRegUsed, c.OpenRegLimit)
	}
}

func (s *TelegramBotService) loadOpenRegState(ctx context.Context) openRegState {
	return openRegState{
		OpenRegOn:    s.openRegEnabled(ctx),
		OpenRegLimit: s.intSetting(ctx, SettingOpenRegLimit, 0),
		OpenRegUsed:  s.intSetting(ctx, SettingOpenRegUsed, 0),
	}
}

func (s *TelegramBotService) intSetting(ctx context.Context, key string, fallback int) int {
	v, err := s.repo.Setting.Get(ctx, key)
	if err != nil {
		return fallback
	}
	return parseIntSettingDefault(v, fallback)
}

// openRegEnabled reports whether bot registration is currently open. It honours
// both the new open-reg switch and the legacy registration switch.
func (s *TelegramBotService) openRegEnabled(ctx context.Context) bool {
	if v, _ := s.repo.Setting.Get(ctx, SettingOpenRegEnabled); v != "" {
		return parseBoolSetting(v, false)
	}
	return s.registrationEnabled(ctx)
}

// openRegistration opens Bot registration for limit new accounts (0 = unlimited)
// and resets the number of slots used in this campaign.
func (s *TelegramBotService) openRegistration(ctx context.Context, limit int) error {
	if limit < 0 {
		limit = 0
	}
	if err := s.repo.Setting.Set(ctx, SettingOpenRegEnabled, "true"); err != nil {
		return err
	}
	if err := s.repo.Setting.Set(ctx, SettingOpenRegLimit, strconv.Itoa(limit)); err != nil {
		return err
	}
	if err := s.repo.Setting.Set(ctx, SettingOpenRegUsed, "0"); err != nil {
		return err
	}
	// 与旧开关同步，兼容系统设置页。
	return s.setRegistrationEnabled(ctx, true)
}

// closeRegistration disables bot registration.
func (s *TelegramBotService) closeRegistration(ctx context.Context) error {
	if err := s.repo.Setting.Set(ctx, SettingOpenRegEnabled, "false"); err != nil {
		return err
	}
	return s.setRegistrationEnabled(ctx, false)
}

// consumeOpenRegSlot increments the used counter and auto-closes registration
// once the quota is exhausted. Call after a successful bot registration.
func (s *TelegramBotService) consumeOpenRegSlot(ctx context.Context) {
	limit := s.intSetting(ctx, SettingOpenRegLimit, 0)
	used := s.intSetting(ctx, SettingOpenRegUsed, 0) + 1
	_ = s.repo.Setting.Set(ctx, SettingOpenRegUsed, strconv.Itoa(used))
	if limit > 0 && used >= limit {
		_ = s.closeRegistration(ctx)
	}
}

// ── 兑换码 ──────────────────────────────────────────────────────────────────

// generateCode creates a random redemption code of the given kind. durationDays
// sets the account validity granted on redeem (0 = permanent). validDays sets
// how long the code itself stays redeemable (0 = never expires).
func (s *TelegramBotService) generateCode(ctx context.Context, kind string, durationDays, validDays int, createdBy string) (*model.RegistrationCode, error) {
	return s.generateCodeWithUses(ctx, kind, durationDays, validDays, 1, createdBy)
}

func (s *TelegramBotService) generateCodeWithUses(ctx context.Context, kind string, durationDays, validDays, maxUses int, createdBy string) (*model.RegistrationCode, error) {
	if kind != model.RegistrationCodeRegister && kind != model.RegistrationCodeRenew {
		kind = model.RegistrationCodeRegister
	}
	if maxUses <= 0 {
		maxUses = 1
	}
	code := &model.RegistrationCode{
		Code:         randomCode(12),
		Kind:         kind,
		DurationDays: durationDays,
		MaxUses:      maxUses,
		CreatedByID:  createdBy,
	}
	if validDays > 0 {
		exp := time.Now().Add(time.Duration(validDays) * 24 * time.Hour)
		code.ExpiresAt = &exp
	}
	if err := s.repo.RegCode.Create(ctx, code); err != nil {
		return nil, err
	}
	return code, nil
}

// lookupRedeemableCode validates a code without consuming it. Callers mark it
// used only after the dependent action (account create / renew) succeeds, so a
// failed action never burns a code.
func (s *TelegramBotService) lookupRedeemableCode(ctx context.Context, raw, wantKind string) (*model.RegistrationCode, string) {
	code := normalizeRedemptionCode(raw)
	if code == "" {
		return nil, "请提供兑换码。"
	}
	rc, err := s.repo.RegCode.FindByCode(ctx, code)
	if err != nil || rc == nil {
		return nil, "兑换码无效。"
	}
	if rc.IsUsed() {
		return nil, "兑换码已被使用。"
	}
	if rc.IsExpired() {
		return nil, "兑换码已过期。"
	}
	if wantKind != "" && rc.Kind != wantKind {
		switch rc.Kind {
		case model.RegistrationCodeRenew:
			return nil, "这是续期兑换码，请在「我的账号」里使用它续期。"
		default:
			return nil, "这是注册兑换码，请用于注册新账号。"
		}
	}
	return rc, ""
}

func normalizeRedemptionCode(raw string) string {
	code := strings.ToUpper(strings.TrimSpace(raw))
	code = strings.NewReplacer(" ", "", "-", "", "_", "").Replace(code)
	return code
}

func looksLikeRedemptionCode(raw string) bool {
	code := normalizeRedemptionCode(raw)
	if len(code) < 8 || len(code) > 32 {
		return false
	}
	for _, ch := range code {
		if !strings.ContainsRune(codeAlphabet, ch) {
			return false
		}
	}
	return true
}

// ── 续期 ────────────────────────────────────────────────────────────────────

// renewUser extends a user's expiry by durationDays. A nil/zero current expiry
// starts from now; a future expiry is extended from that point. durationDays<=0
// sets the account to never expire (permanent).
func renewExpiry(current *time.Time, durationDays int) *time.Time {
	if durationDays <= 0 {
		return nil // permanent
	}
	base := time.Now()
	if current != nil && current.After(base) {
		base = *current
	}
	exp := base.Add(time.Duration(durationDays) * 24 * time.Hour)
	return &exp
}

// applyRenewal renews a user account and clears any expiry-related suspension.
func (s *TelegramBotService) applyRenewal(ctx context.Context, userID string, durationDays int) error {
	u, err := s.repo.User.FindByID(ctx, userID)
	if err != nil || u == nil {
		return fmt.Errorf("user not found")
	}
	exp := renewExpiry(u.ExpiredAt, durationDays)
	updates := map[string]any{"expired_at": exp, "is_active": true}
	return s.repo.User.UpdateFields(ctx, userID, updates)
}

// ── 签到 ────────────────────────────────────────────────────────────────────

// signInResult 描述一次签到的结果。
type signInResult struct {
	AlreadySigned bool
	Streak        int
	Total         int
}

// signIn records a daily sign-in for the user, tracking consecutive-day streaks
// only (no points). A second sign-in on the same calendar day is a no-op.
func (s *TelegramBotService) signIn(ctx context.Context, userID string) (signInResult, error) {
	now := time.Now()
	today := now.Truncate(24 * time.Hour)
	rec, err := s.repo.SignIn.Get(ctx, userID)
	if err != nil {
		return signInResult{}, err
	}
	if rec == nil {
		rec = &model.SignIn{UserID: userID, LastSignIn: now, StreakDays: 1, TotalDays: 1}
		if err := s.repo.SignIn.Save(ctx, rec); err != nil {
			return signInResult{}, err
		}
		return signInResult{Streak: 1, Total: 1}, nil
	}
	last := rec.LastSignIn.Truncate(24 * time.Hour)
	switch {
	case last.Equal(today):
		return signInResult{AlreadySigned: true, Streak: rec.StreakDays, Total: rec.TotalDays}, nil
	case last.Equal(today.Add(-24 * time.Hour)):
		rec.StreakDays++
	default:
		rec.StreakDays = 1 // streak broken
	}
	rec.TotalDays++
	rec.LastSignIn = now
	if err := s.repo.SignIn.Save(ctx, rec); err != nil {
		return signInResult{}, err
	}
	return signInResult{Streak: rec.StreakDays, Total: rec.TotalDays}, nil
}

// ── helpers ─────────────────────────────────────────────────────────────────

const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no ambiguous 0/O/1/I

func randomCode(n int) string {
	b := make([]byte, n)
	secureRandomBytes(b)
	out := make([]byte, n)
	for i := range b {
		out[i] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return string(out)
}

// formatExpiry renders a user's expiry status for display.
func formatExpiry(t *time.Time) string {
	if t == nil {
		return "永久有效"
	}
	if time.Now().After(*t) {
		return "已过期（" + t.Format("2006-01-02") + "）"
	}
	days := int(time.Until(*t).Hours() / 24)
	return fmt.Sprintf("%s（剩 %d 天）", t.Format("2006-01-02"), days)
}
