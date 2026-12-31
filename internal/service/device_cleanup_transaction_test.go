package service

import (
	"context"
	"errors"
	"testing"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/ShukeBta/MediaStationGo/internal/model"
)

func TestCleanupDeleteTransaction(t *testing.T) {
	for _, failure := range []string{"device", "user", "none"} {
		t.Run(failure, func(t *testing.T) {
			ctx := t.Context()
			repos, _ := newBotTestService(t)
			device := NewDeviceService(zap.NewNop(), repos)
			user := &model.User{Username: "viewer", PasswordHash: "x", Role: "user", IsActive: true}
			if err := repos.User.Create(ctx, user); err != nil {
				t.Fatal(err)
			}
			if err := repos.UserDevice.Create(ctx, &model.UserDevice{UserID: user.ID, DeviceID: "tv"}); err != nil {
				t.Fatal(err)
			}
			if err := repos.DB.Create(&model.TelegramBinding{UserID: user.ID, TelegramUserID: 123, ChatID: 123}).Error; err != nil {
				t.Fatal(err)
			}
			if err := repos.Setting.Set(ctx, SettingAccountCleanupEnabled, "true"); err != nil {
				t.Fatal(err)
			}
			if err := repos.Setting.Set(ctx, SettingAccountCleanupRules, `[{"type":"signin_streak","enabled":true,"min_count":1}]`); err != nil {
				t.Fatal(err)
			}
			notified := 0
			device.notifyCleanup = func(_ context.Context, target model.TelegramBinding, _ string) {
				notified++
				if target.UserID != user.ID || target.ChatID != 123 {
					t.Errorf("unexpected target: %+v", target)
				}
				var count int64
				if err := repos.DB.Model(&model.TelegramBinding{}).Count(&count).Error; err != nil || count != 0 {
					t.Errorf("notification before commit: count=%d err=%v", count, err)
				}
			}
			fault := errors.New("delete failure")
			if err := repos.DB.Callback().Delete().Before("gorm:delete").Register("test:cleanup_delete", func(db *gorm.DB) {
				switch db.Statement.Model.(type) {
				case *model.UserDevice:
					if failure == "device" {
						db.AddError(fault)
					}
				case *model.User:
					if failure == "user" {
						db.AddError(fault)
					}
				}
			}); err != nil {
				t.Fatal(err)
			}
			n, err := device.SweepAccountCleanup(ctx)
			want := int64(1)
			if failure == "none" {
				want = 0
				if err != nil || n != 1 || notified != 1 {
					t.Errorf("removed=%d notified=%d err=%v", n, notified, err)
				}
				if n, err = device.SweepAccountCleanup(ctx); err != nil || n != 0 || notified != 1 {
					t.Errorf("repeat removed=%d notified=%d err=%v", n, notified, err)
				}
			} else if !errors.Is(err, fault) || n != 0 || notified != 0 {
				t.Errorf("removed=%d notified=%d err=%v", n, notified, err)
			}
			for _, m := range []any{&model.User{}, &model.UserDevice{}, &model.TelegramBinding{}} {
				var count int64
				if err := repos.DB.Model(m).Count(&count).Error; err != nil || count != want {
					t.Errorf("%T count=%d want=%d err=%v", m, count, want, err)
				}
			}
			if failure != "none" {
				var live model.User
				if err := repos.DB.First(&live, "id = ?", user.ID).Error; err != nil || live.Username != user.Username {
					t.Errorf("username=%q err=%v", live.Username, err)
				}
			}
		})
	}
}

func TestCleanupRechecksProtectionBeforeDeletion(t *testing.T) {
	ctx := t.Context()
	repos, _ := newBotTestService(t)
	device := NewDeviceService(zap.NewNop(), repos)
	user := &model.User{Username: "viewer", PasswordHash: "x", Role: "user", IsActive: true}
	if err := repos.User.Create(ctx, user); err != nil {
		t.Fatal(err)
	}
	cfg := botConfig{AccountCleanupRules: []accountCleanupRule{{Type: "signin_streak", Enabled: true, MinCount: 1}}}
	got, err := device.accountCleanupCandidates(ctx, cfg)
	if err != nil || len(got) != 1 {
		t.Fatalf("candidates=%v err=%v", got, err)
	}
	if err := repos.Setting.Set(ctx, SettingProtectedUserIDs, user.ID); err != nil {
		t.Fatal(err)
	}
	if deleted, _, err := device.deleteCleanupCandidate(ctx, got[0].UserID); deleted || err != nil {
		t.Fatalf("deleted=%t err=%v", deleted, err)
	}
	if live, err := repos.User.FindByID(ctx, user.ID); err != nil || live == nil {
		t.Fatalf("protected user missing: %v", err)
	}
}
