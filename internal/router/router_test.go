package router_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"perpus/internal/config"
	"perpus/internal/router"
	"perpus/internal/tenant"

	"golang.org/x/crypto/bcrypt"
)

func newTestConfig(t *testing.T) config.Config {
	t.Helper()
	dir := t.TempDir()
	cfg := config.Load()
	cfg.BcryptCost = bcrypt.MinCost
	cfg.DBPath = filepath.Join(dir, "legacy.db")
	cfg.UploadDir = filepath.Join(dir, "legacy-uploads")
	cfg.ControlDBPath = filepath.Join(dir, "control.db")
	cfg.TenantsDir = filepath.Join(dir, "tenants")
	cfg.SeedDir = filepath.Join(dir, "seed")
	cfg.PlatformDomains = []string{"admin.test"}
	cfg.DefaultDomains = []string{"example.com"}
	cfg.DefaultTenantSlug = "default"
	cfg.PlatformAdminEmail = "platform@test.local"
	cfg.PlatformAdminPassword = "password"
	cfg.TenantBaseDomain = ""
	cfg.CloudflareAPIToken = ""
	cfg.CloudflareZoneID = ""
	cfg.CloudflareProxied = false
	cfg.FlyAPIToken = ""
	cfg.FlyAppName = ""
	return cfg
}

func newTestEnv(t *testing.T) (config.Config, *tenant.Manager) {
	t.Helper()
	cfg := newTestConfig(t)
	mgr, err := tenant.NewManager(cfg)
	if err != nil {
		t.Fatalf("tenant manager: %v", err)
	}
	t.Cleanup(func() {
		if err := mgr.Close(); err != nil {
			t.Errorf("close manager: %v", err)
		}
	})
	return cfg, mgr
}

func newServerWithDB(t *testing.T) (http.Handler, *sql.DB) {
	t.Helper()
	cfg, mgr := newTestEnv(t)
	rt, err := mgr.RuntimeBySlug(context.Background(), "default")
	if err != nil {
		t.Fatalf("default runtime: %v", err)
	}
	return router.New(cfg, mgr), rt.DB
}

func newServer(t *testing.T) http.Handler {
	t.Helper()
	handler, _ := newServerWithDB(t)
	return handler
}

func TestHealth(t *testing.T) {
	srv := newServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %q, want ok", body["status"])
	}
}

func TestIndexPage(t *testing.T) {
	srv := newServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("content-type = %q, want text/html", ct)
	}
}

func TestUnknownAPIPathReturnsJSON404(t *testing.T) {
	srv := newServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/missing", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("content-type = %q, want application/json", ct)
	}
}

func TestUnknownPageReturnsHTML404(t *testing.T) {
	srv := newServer(t)
	req := httptest.NewRequest(http.MethodGet, "/missing-page", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("content-type = %q, want text/html", ct)
	}
}
