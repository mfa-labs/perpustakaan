package router_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"perpus/internal/router"
)

func platformLogin(t *testing.T, srv http.Handler, email, password string) string {
	t.Helper()
	rec := doJSONHost(t, srv, http.MethodPost, "admin.test", "/api/platform/auth/login", map[string]any{
		"email":    email,
		"password": password,
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("platform login failed: %d %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode platform login: %v", err)
	}
	token, _ := body["token"].(string)
	if token == "" {
		t.Fatal("platform login returned no token")
	}
	return token
}

func TestPlatformTenantManagementAndClearReset(t *testing.T) {
	cfg, mgr := newTestEnv(t)
	srv := router.New(cfg, mgr)

	token := platformLogin(t, srv, "platform@test.local", "password")

	// Platform API requires authentication.
	if rec := doJSONHost(t, srv, http.MethodGet, "admin.test", "/api/platform/tenants", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous platform list: %d, want 401", rec.Code)
	}

	list := decodeJSON(t, doJSONHost(t, srv, http.MethodGet, "admin.test", "/api/platform/tenants", nil, token))
	if data, _ := list["data"].([]any); len(data) == 0 {
		t.Fatal("expected at least the default tenant")
	}

	createRec := doJSONHost(t, srv, http.MethodPost, "admin.test", "/api/platform/tenants", map[string]any{
		"slug":           "gamma",
		"name":           "Gamma",
		"domains":        []string{"g.test", "www.g.test"},
		"admin_email":    "gamma@admin.test",
		"admin_password": "secret123",
	}, token)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create tenant: %d %s", createRec.Code, createRec.Body.String())
	}
	created := decodeJSON(t, createRec)
	tenantID := int64(created["id"].(float64))
	if domains, _ := created["domains"].([]any); len(domains) != 2 {
		t.Errorf("created domains = %v, want 2", domains)
	}

	// New tenant is immediately reachable on its domain and uses the provided admin.
	if rec := doGetHost(t, srv, "g.test", "/api/public/katalog", nil, ""); rec.Code != http.StatusOK {
		t.Errorf("new tenant public catalog: %d, want 200", rec.Code)
	}
	tenantToken := loginHost(t, srv, "g.test", "gamma@admin.test", "secret123")
	if rec := doJSONHost(t, srv, http.MethodGet, "g.test", "/api/auth/me", nil, tenantToken); rec.Code != http.StatusOK {
		t.Errorf("new tenant admin login: %d, want 200", rec.Code)
	}

	idPath := "/api/platform/tenants/" + strconv.FormatInt(tenantID, 10)

	// Add and remove domains.
	addRec := doJSONHost(t, srv, http.MethodPost, "admin.test", idPath+"/domains", map[string]any{"domain": "alias.test"}, token)
	if addRec.Code != http.StatusOK {
		t.Fatalf("add domain: %d %s", addRec.Code, addRec.Body.String())
	}
	if rec := doGetHost(t, srv, "alias.test", "/api/public/katalog", nil, ""); rec.Code != http.StatusOK {
		t.Errorf("alias domain catalog: %d, want 200", rec.Code)
	}
	removeRec := doJSONHost(t, srv, http.MethodDelete, "admin.test", idPath+"/domains/www.g.test", nil, token)
	if removeRec.Code != http.StatusOK {
		t.Fatalf("remove domain: %d %s", removeRec.Code, removeRec.Body.String())
	}
	if rec := doGetHost(t, srv, "www.g.test", "/api/public/katalog", nil, ""); rec.Code != http.StatusNotFound {
		t.Errorf("removed domain catalog: %d, want 404", rec.Code)
	}

	// Platform endpoints are not exposed on tenant hosts, and tenant endpoints
	// are not exposed on the platform host.
	if rec := doJSONHost(t, srv, http.MethodGet, "example.com", "/api/platform/tenants", nil, token); rec.Code != http.StatusNotFound {
		t.Errorf("platform API on tenant host: %d, want 404", rec.Code)
	}
	if rec := doJSONHost(t, srv, http.MethodGet, "admin.test", "/api/public/katalog", nil, ""); rec.Code != http.StatusNotFound {
		t.Errorf("tenant API on platform host: %d, want 404", rec.Code)
	}

	// Clear requires explicit confirmation.
	noConfirm := doJSONHost(t, srv, http.MethodPost, "admin.test", idPath+"/clear", map[string]any{}, token)
	if noConfirm.Code != http.StatusUnprocessableEntity || !hasError(t, noConfirm, "confirm") {
		t.Errorf("clear without confirm: %d %s", noConfirm.Code, noConfirm.Body.String())
	}

	// Clear wipes tenant data and uploads, keeping the tenant record/domains.
	clearRec := doJSONHost(t, srv, http.MethodPost, "admin.test", idPath+"/clear", map[string]any{"confirm": true}, token)
	if clearRec.Code != http.StatusOK {
		t.Fatalf("clear tenant: %d %s", clearRec.Code, clearRec.Body.String())
	}
	empty := decodeJSON(t, doGetHost(t, srv, "g.test", "/api/public/katalog", map[string]string{"per_page": "100"}, ""))
	if data, _ := empty["data"].([]any); len(data) != 0 {
		t.Errorf("cleared tenant still has %d books", len(data))
	}
	if rec := doJSONHost(t, srv, http.MethodPost, "g.test", "/api/auth/login", map[string]any{
		"credentials": "gamma@admin.test",
		"password":    "secret123",
	}, ""); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("login on cleared tenant: %d, want 422", rec.Code)
	}
	// Tenant record and domains still exist after clear.
	stillListed := decodeJSON(t, doJSONHost(t, srv, http.MethodGet, "admin.test", "/api/platform/tenants", nil, token))
	if data, _ := stillListed["data"].([]any); len(data) < 2 {
		t.Errorf("tenant disappeared after clear: %v", stillListed)
	}

	// Reset restores the seed template.
	resetRec := doJSONHost(t, srv, http.MethodPost, "admin.test", idPath+"/reset", map[string]any{}, token)
	if resetRec.Code != http.StatusOK {
		t.Fatalf("reset tenant: %d %s", resetRec.Code, resetRec.Body.String())
	}
	restored := decodeJSON(t, doGetHost(t, srv, "g.test", "/api/public/katalog", map[string]string{"per_page": "100"}, ""))
	if data, _ := restored["data"].([]any); len(data) == 0 {
		t.Error("reset tenant has no seed books")
	}
	loginHost(t, srv, "g.test", "admin@perpus.sch.id", "password")
}

func TestPlatformTenantKindAndDomainStatusWithoutAutomation(t *testing.T) {
	cfg, mgr := newTestEnv(t)
	srv := router.New(cfg, mgr)
	token := platformLogin(t, srv, "platform@test.local", "password")

	statusRec := doJSONHost(t, srv, http.MethodGet, "admin.test", "/api/platform/domains/status", nil, token)
	if statusRec.Code != http.StatusOK {
		t.Fatalf("domain status: %d %s", statusRec.Code, statusRec.Body.String())
	}
	status := decodeJSON(t, statusRec)
	if configured, _ := status["configured"].(bool); configured {
		t.Errorf("configured = true without credentials: %v", status)
	}
	if baseDomain, _ := status["base_domain"].(string); baseDomain != "" {
		t.Errorf("base_domain = %q, want empty in test config", baseDomain)
	}
	if message, _ := status["error"].(string); message == "" {
		t.Errorf("expected status error when base domain/credentials unset: %v", status)
	}

	setupRec := doJSONHost(t, srv, http.MethodPost, "admin.test", "/api/platform/domains/setup", map[string]any{}, token)
	if setupRec.Code != http.StatusUnprocessableEntity {
		t.Errorf("setup without automation: %d %s, want 422", setupRec.Code, setupRec.Body.String())
	}

	invalidKind := doJSONHost(t, srv, http.MethodPost, "admin.test", "/api/platform/tenants", map[string]any{
		"slug": "badkind", "name": "Bad Kind", "kind": "unknown", "domains": []string{"badkind.test"},
	}, token)
	if invalidKind.Code != http.StatusUnprocessableEntity || !hasError(t, invalidKind, "kind") {
		t.Errorf("invalid kind: %d %s", invalidKind.Code, invalidKind.Body.String())
	}

	createRec := doJSONHost(t, srv, http.MethodPost, "admin.test", "/api/platform/tenants", map[string]any{
		"slug": "umkm-satu", "name": "UMKM Satu", "kind": "umkm", "domains": []string{"umkm.test"},
	}, token)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create umkm tenant: %d %s", createRec.Code, createRec.Body.String())
	}
	created := decodeJSON(t, createRec)
	if created["kind"] != "umkm" {
		t.Errorf("kind = %v, want umkm", created["kind"])
	}
	tenantID := int64(created["id"].(float64))

	kindUpdate := doJSONHost(t, srv, http.MethodPut, "admin.test",
		"/api/platform/tenants/"+strconv.FormatInt(tenantID, 10),
		map[string]any{"kind": "website_sekolah"}, token)
	if kindUpdate.Code != http.StatusOK {
		t.Fatalf("update kind: %d %s", kindUpdate.Code, kindUpdate.Body.String())
	}
	updated := decodeJSON(t, kindUpdate)
	if updated["kind"] != "website_sekolah" || updated["name"] != "UMKM Satu" {
		t.Errorf("kind update result = %v", updated)
	}

	nameUpdate := doJSONHost(t, srv, http.MethodPut, "admin.test",
		"/api/platform/tenants/"+strconv.FormatInt(tenantID, 10),
		map[string]any{"name": "UMKM Baru"}, token)
	if nameUpdate.Code != http.StatusOK {
		t.Fatalf("update name: %d %s", nameUpdate.Code, nameUpdate.Body.String())
	}
	updated = decodeJSON(t, nameUpdate)
	if updated["name"] != "UMKM Baru" || updated["kind"] != "website_sekolah" {
		t.Errorf("name update result = %v", updated)
	}

	refreshRec := doJSONHost(t, srv, http.MethodPost, "admin.test",
		"/api/platform/tenants/"+strconv.FormatInt(tenantID, 10)+"/domains/umkm.test/refresh",
		map[string]any{}, token)
	if refreshRec.Code != http.StatusUnprocessableEntity {
		t.Errorf("refresh without automation: %d %s, want 422", refreshRec.Code, refreshRec.Body.String())
	}
}
