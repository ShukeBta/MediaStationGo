package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/ShukeBta/MediaStationGo/internal/model"
)

func TestCleanupReadFailureAbortsWholeBatch(t *testing.T) {
	for _, failure := range []string{"admin", "protected", "watch_hours", "signin_streak"} {
		t.Run(failure, func(t *testing.T) {
			ctx := t.Context()
			repos, _ := newBotTestService(t)
			device := NewDeviceService(zap.NewNop(), repos)
			notified := 0
			device.SetNotifier(func(context.Context, string, string) { notified++ })
			for _, name := range []string{"first", "second"} {
				if err := repos.User.Create(ctx, &model.User{Username: name, PasswordHash: "x", Role: "user", IsActive: true}); err != nil {
					t.Fatal(err)
				}
			}
			for key, value := range map[string]string{
				model.WatchTrackingSince:     "2020-01-01T00:00:00Z",
				SettingAccountCleanupEnabled: "true",
				SettingAccountCleanupRules:   `[{"type":"watch_hours","enabled":true,"min_hours":1},{"type":"signin_streak","enabled":true,"min_count":1}]`,
			} {
				if err := repos.Setting.Set(ctx, key, value); err != nil {
					t.Fatal(err)
				}
			}
			// Missing watch data and sign-in rows are valid zero values.
			if got, err := device.PreviewAccountCleanup(ctx); err != nil || len(got) != 2 {
				t.Fatalf("healthy preview: %v, %v", got, err)
			}
			fault := errors.New("injected cleanup read failure")
			reads := 0
			inject := func(db *gorm.DB) {
				switch db.Statement.Model.(type) {
				case *model.User:
					if failure == "admin" && strings.Contains(fmt.Sprint(db.Statement.Clauses["WHERE"]), "role") {
						db.AddError(fault)
					}
					return
				case *model.Setting:
					if failure == "protected" && strings.Contains(fmt.Sprint(db.Statement.Clauses["WHERE"]), SettingProtectedUserIDs) {
						db.AddError(fault)
					}
					return
				case *model.WatchMinute:
					if failure != "watch_hours" {
						return
					}
				case *model.SignIn:
					if failure != "signin_streak" {
						return
					}
				default:
					return
				}
				reads++
				if reads == 2 {
					db.AddError(fault)
				}
			}
			if err := repos.DB.Callback().Row().Before("gorm:row").Register("test:cleanup", inject); err != nil {
				t.Fatal(err)
			}
			if err := repos.DB.Callback().Query().Before("gorm:query").Register("test:cleanup", inject); err != nil {
				t.Fatal(err)
			}
			if got, err := device.PreviewAccountCleanup(ctx); !errors.Is(err, fault) || len(got) != 0 {
				t.Errorf("failed preview: %v, %v", got, err)
			}
			reads = 0
			if n, err := device.SweepAccountCleanup(ctx); !errors.Is(err, fault) || n != 0 || notified != 0 {
				t.Errorf("removed=%d notified=%d err=%v", n, notified, err)
			}
			if users, err := repos.User.List(ctx); err != nil || len(users) != 2 {
				t.Fatalf("remaining users=%d err=%v", len(users), err)
			}
		})
	}
}

func TestCleanupPreservesAdminsAndProtectedUsers(t *testing.T) {
	ctx := t.Context()
	repos, _ := newBotTestService(t)
	device := NewDeviceService(zap.NewNop(), repos)
	for _, name := range []string{"admin", "protected", "eligible"} {
		user := &model.User{Username: name, PasswordHash: "x", Role: "user", IsActive: true}
		if name == "admin" {
			user.Role = "admin"
		}
		if err := repos.User.Create(ctx, user); err != nil {
			t.Fatal(err)
		}
		if name == "protected" {
			if err := repos.Setting.Set(ctx, SettingProtectedUserIDs, "other，"+user.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	cfg := botConfig{AccountCleanupRules: []accountCleanupRule{{Type: "signin_streak", Enabled: true, MinCount: 1}}}
	got, err := device.accountCleanupCandidates(ctx, cfg)
	if err != nil || len(got) != 1 || got[0].Username != "eligible" {
		t.Fatalf("unexpected candidates: %v, %v", got, err)
	}
}
