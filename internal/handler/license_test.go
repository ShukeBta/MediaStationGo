package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ShukeBta/MediaStationGo/internal/model"
	"github.com/ShukeBta/MediaStationGo/internal/service"
	"github.com/gin-gonic/gin"
)

func TestLicenseStatusIsLocalAndAdminOnly(t *testing.T) {
	cfg, svc, admin := currentRoleTestServices(t)
	token, err := svc.Auth.IssueToken(admin)
	if err != nil {
		t.Fatal(err)
	}
	// The compatibility handler must not even need a settings repository.
	svc.Repo.Setting = nil
	router := gin.New()
	Register(router, cfg, svc.Log, svc)
	const path = "/api/license/status"
	anon := httptest.NewRecorder()
	router.ServeHTTP(anon, httptest.NewRequest(http.MethodGet, path, nil))
	if anon.Code != http.StatusUnauthorized {
		t.Errorf("anonymous status = %d", anon.Code)
	}
	w := currentRoleRequest(t, router, token, http.MethodGet, path, "", http.StatusOK)
	var response map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{"active": "false", "activation": "null", "license_required": "false", "max_users": "null", "unlimited_users": "true"} {
		if string(response[k]) != want {
			t.Errorf("%s = %s, want %s", k, response[k], want)
		}
	}
	for _, route := range []string{"/api/license/activate", "/api/license/heartbeat"} {
		currentRoleRequest(t, router, token, http.MethodPost, route, "{}", http.StatusNotFound)
	}
	// Modify the test fixture via the repo; the middleware must not trust a
	// privileged role that remains in an already-issued JWT.
	if err := svc.Repo.User.UpdateFields(t.Context(), admin.ID, map[string]any{"role": "user"}); err != nil {
		t.Fatal(err)
	}
	currentRoleRequest(t, router, token, http.MethodGet, path, "", http.StatusForbidden)
}

func TestRetiredLicenseSettingsAreNotExposedOrWritable(t *testing.T) {
	cfg, svc, admin := currentRoleTestServices(t)
	token, err := svc.Auth.IssueToken(admin)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	const key, fixture = "license.activation", "historical-fixture"
	if err := svc.Repo.Setting.Set(ctx, key, fixture); err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	Register(router, cfg, svc.Log, svc)
	for _, path := range []string{"/api/admin/settings", "/api/system/config", "/api/settings/schema"} {
		w := currentRoleRequest(t, router, token, http.MethodGet, path, "", http.StatusOK)
		if strings.Contains(w.Body.String(), "license.") || strings.Contains(w.Body.String(), fixture) {
			t.Errorf("retired license settings in %s", path)
		}
	}
	currentRoleRequest(t, router, token, http.MethodPut, "/api/admin/settings", `{"key":"license.activation","value":"replacement"}`, http.StatusBadRequest)
	if v, err := svc.Repo.Setting.Get(ctx, key); err != nil || v != fixture {
		t.Fatal("old record was modified", err)
	}
	currentRoleRequest(t, router, token, http.MethodPut, "/api/admin/settings", `{"key":"tmdb.language","value":"zh-CN"}`, http.StatusNoContent)
}

func TestAdminCreateBeyondTwentyDoesNotEnablePublicSignup(t *testing.T) {
	cfg, svc, admin := currentRoleTestServices(t)
	ctx := t.Context()
	if err := svc.Repo.DB.AutoMigrate(&model.RefreshToken{}); err != nil {
		t.Fatal(err)
	}
	svc.Auth = service.NewAuthService(cfg, svc.Log, svc.Repo, service.NewTokenService(cfg, svc.Log, svc.Repo), svc.Permissions)
	for i := 2; i < 20; i++ {
		if err := svc.Repo.User.Create(ctx, &model.User{Username: fmt.Sprintf("test-viewer-%d", i), Role: "user", Tier: "free", IsActive: true}); err != nil {
			t.Fatal(err)
		}
	}
	token, err := svc.Auth.IssueToken(admin)
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	Register(router, cfg, svc.Log, svc)
	const creds = `{"username":"viewer-21","password":"fixture-password"}`
	currentRoleRequest(t, router, token, http.MethodPost, "/api/auth/register", creds, http.StatusNotFound)
	currentRoleRequest(t, router, token, http.MethodPost, "/api/admin/users", creds, http.StatusCreated)
	viewer, err := svc.Repo.User.FindByUsername(ctx, "viewer-21")
	if err != nil || viewer == nil || viewer.Role != "user" {
		t.Fatalf("new viewer=%+v, err=%v", viewer, err)
	}
	viewerToken, err := svc.Auth.IssueToken(viewer)
	if err != nil {
		t.Fatal(err)
	}
	currentRoleRequest(t, router, viewerToken, http.MethodPost, "/api/admin/users", creds, http.StatusForbidden)
	currentRoleRequest(t, router, token, http.MethodPost, "/api/admin/users", creds, http.StatusConflict)
}
