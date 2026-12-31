package router_test

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"perpus/internal/router"
	"perpus/internal/tenant"
)

func categoryIDForHost(t *testing.T, srv http.Handler, host, token string) string {
	t.Helper()
	rec := doJSONHost(t, srv, http.MethodGet, host, "/api/categories?per_page=5", nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("categories on %s: %d %s", host, rec.Code, rec.Body.String())
	}
	body := decodeJSON(t, rec)
	data, _ := body["data"].([]any)
	if len(data) == 0 {
		t.Fatalf("no categories on %s", host)
	}
	return strconv.Itoa(int(data[0].(map[string]any)["id"].(float64)))
}

func createBookOnHost(t *testing.T, srv http.Handler, host, token, title string) int64 {
	t.Helper()
	fields := map[string]string{
		"title":      title,
		"author":     "Penulis Isolasi",
		"publisher":  "Penerbit Isolasi",
		"year":       "2022",
		"language":   "Indonesia",
		"stock":      "1",
		"categoryId": categoryIDForHost(t, srv, host, token),
	}
	rec := doMultipartHost(t, srv, http.MethodPost, host, "/api/books", fields, nil, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create book on %s: %d %s", host, rec.Code, rec.Body.String())
	}
	body := decodeJSON(t, rec)
	return int64(body["id"].(float64))
}

func catalogTitles(t *testing.T, srv http.Handler, host, search string) []string {
	t.Helper()
	rec := doGetHost(t, srv, host, "/api/public/katalog", map[string]string{"search": search}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("katalog on %s: %d %s", host, rec.Code, rec.Body.String())
	}
	body := decodeJSON(t, rec)
	data, _ := body["data"].([]any)
	titles := make([]string, 0, len(data))
	for _, item := range data {
		row := item.(map[string]any)
		if title, ok := row["title"].(string); ok {
			titles = append(titles, title)
		}
	}
	return titles
}

func TestTenantIsolationByHost(t *testing.T) {
	cfg, mgr := newTestEnv(t)
	srv := router.New(cfg, mgr)
	if _, err := mgr.CreateTenant(context.Background(), tenant.CreateTenantParams{
		Slug: "beta", Name: "Beta", Domains: []string{"b.test"},
	}); err != nil {
		t.Fatalf("create beta: %v", err)
	}

	tokenA := loginHost(t, srv, "example.com", "admin@perpus.sch.id", "password")
	tokenB := loginHost(t, srv, "b.test", "admin@perpus.sch.id", "password")

	// A token issued for one tenant must never authenticate on another host.
	if rec := doJSONHost(t, srv, http.MethodGet, "b.test", "/api/auth/me", nil, tokenA); rec.Code != http.StatusUnauthorized {
		t.Errorf("tenant A token on tenant B: %d, want 401", rec.Code)
	}
	if rec := doJSONHost(t, srv, http.MethodGet, "example.com", "/api/auth/me", nil, tokenB); rec.Code != http.StatusUnauthorized {
		t.Errorf("tenant B token on tenant A: %d, want 401", rec.Code)
	}

	freeA := createBookOnHost(t, srv, "example.com", tokenA, "Buku Khusus Alfa")
	_ = createBookOnHost(t, srv, "b.test", tokenB, "Buku Khusus Beta")

	if titles := catalogTitles(t, srv, "example.com", "Buku Khusus"); len(titles) != 1 || titles[0] != "Buku Khusus Alfa" {
		t.Errorf("catalog on tenant A = %v, want only Buku Khusus Alfa", titles)
	}
	if titles := catalogTitles(t, srv, "b.test", "Buku Khusus"); len(titles) != 1 || titles[0] != "Buku Khusus Beta" {
		t.Errorf("catalog on tenant B = %v, want only Buku Khusus Beta", titles)
	}
	if titles := catalogTitles(t, srv, "b.test", "Buku Khusus Alfa"); len(titles) != 0 {
		t.Errorf("tenant A book leaked into tenant B: %v", titles)
	}
	if titles := catalogTitles(t, srv, "example.com", "Buku Khusus Beta"); len(titles) != 0 {
		t.Errorf("tenant B book leaked into tenant A: %v", titles)
	}

	// The same numeric id refers to each tenant's own row, never another's data.
	rec := doJSONHost(t, srv, http.MethodGet, "b.test", "/api/books/"+strconv.FormatInt(freeA, 10), nil, tokenB)
	if rec.Code == http.StatusOK {
		title, _ := decodeJSON(t, rec)["title"].(string)
		if title != "Buku Khusus Beta" {
			t.Errorf("tenant B id %d returned %q, want its own Buku Khusus Beta", freeA, title)
		}
	}

	// Settings are per tenant as well.
	update := doJSONHost(t, srv, http.MethodPut, "example.com", "/api/settings",
		map[string]any{"school_name": "Sekolah Alfa"}, tokenA)
	if update.Code != http.StatusOK {
		t.Fatalf("update settings A: %d %s", update.Code, update.Body.String())
	}
	contactB := decodeJSON(t, doGetHost(t, srv, "b.test", "/api/public/contact-info", nil, ""))
	if contactB["school_name"] == "Sekolah Alfa" {
		t.Errorf("tenant A setting leaked into tenant B")
	}

	// Unknown hosts are rejected with JSON for API paths and HTML for pages.
	unknownAPI := doGetHost(t, srv, "ghost.test", "/api/public/katalog", nil, "")
	if unknownAPI.Code != http.StatusNotFound || !strings.HasPrefix(unknownAPI.Header().Get("Content-Type"), "application/json") {
		t.Errorf("unknown host API: %d %q, want 404 JSON", unknownAPI.Code, unknownAPI.Header().Get("Content-Type"))
	}
	unknownPage := doGetHost(t, srv, "ghost.test", "/katalog", nil, "")
	if unknownPage.Code != http.StatusNotFound || !strings.HasPrefix(unknownPage.Header().Get("Content-Type"), "text/html") {
		t.Errorf("unknown host page: %d %q, want 404 HTML", unknownPage.Code, unknownPage.Header().Get("Content-Type"))
	}

	// Host matching is case-insensitive and ignores the port.
	normalized := doGetHost(t, srv, "EXAMPLE.COM:8080", "/api/public/katalog", nil, "")
	if normalized.Code != http.StatusOK {
		t.Errorf("normalized host: %d, want 200", normalized.Code)
	}
}

func TestApexDomainServesAgencyLanding(t *testing.T) {
	cfg := newTestConfig(t)
	cfg.TenantBaseDomain = "gradiva.test"
	mgr, err := tenant.NewManager(cfg)
	if err != nil {
		t.Fatalf("tenant manager: %v", err)
	}
	t.Cleanup(func() { _ = mgr.Close() })
	srv := router.New(cfg, mgr)
	if _, err := mgr.CreateTenant(context.Background(), tenant.CreateTenantParams{
		Slug: "demo", Name: "Demo", Domains: []string{"demo.gradiva.test"},
	}); err != nil {
		t.Fatalf("create demo: %v", err)
	}

	landing := doGetHost(t, srv, "gradiva.test", "/", nil, "")
	if landing.Code != http.StatusOK || !strings.HasPrefix(landing.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("apex landing: %d %q", landing.Code, landing.Header().Get("Content-Type"))
	}
	if body := landing.Body.String(); !strings.Contains(body, "Gradiva") || !strings.Contains(body, "Digital Agency") {
		t.Errorf("landing page body missing agency copy")
	}

	// Tenant subdomains and platform hosts keep their own routing.
	if rec := doGetHost(t, srv, "demo.gradiva.test", "/api/public/katalog", nil, ""); rec.Code != http.StatusOK {
		t.Errorf("tenant subdomain on apex base: %d", rec.Code)
	}
	if rec := doJSONHost(t, srv, http.MethodGet, "gradiva.test", "/api/public/katalog", nil, ""); rec.Code != http.StatusNotFound {
		t.Errorf("tenant API on apex: %d, want 404", rec.Code)
	}
	if rec := doGetHost(t, srv, "gradiva.test", "/katalog", nil, ""); rec.Code != http.StatusNotFound {
		t.Errorf("unknown page on apex: %d, want 404", rec.Code)
	}

	// The apex cannot be claimed by a tenant.
	existing, err := mgr.Resolve(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("resolve default tenant: %v", err)
	}
	if _, err := mgr.AddDomain(context.Background(), existing.ID, "gradiva.test"); !errors.Is(err, tenant.ErrReservedDomain) {
		t.Errorf("claim apex err = %v, want ErrReservedDomain", err)
	}
}

func TestTenantUploadIsolation(t *testing.T) {
	cfg, mgr := newTestEnv(t)
	srv := router.New(cfg, mgr)
	if _, err := mgr.CreateTenant(context.Background(), tenant.CreateTenantParams{
		Slug: "beta", Name: "Beta", Domains: []string{"b.test"},
	}); err != nil {
		t.Fatalf("create beta: %v", err)
	}

	tokenA := loginHost(t, srv, "example.com", "admin@perpus.sch.id", "password")
	tokenB := loginHost(t, srv, "b.test", "admin@perpus.sch.id", "password")

	fields := map[string]string{
		"title":      "Buku Cover Alfa",
		"author":     "Penulis",
		"publisher":  "Penerbit",
		"year":       "2023",
		"language":   "Indonesia",
		"stock":      "1",
		"categoryId": categoryIDForHost(t, srv, "example.com", tokenA),
	}
	createCover := doMultipartHost(t, srv, http.MethodPost, "example.com", "/api/books",
		fields, &filePart{field: "coverImage", filename: "cover.png", data: pngHeader}, tokenA)
	if createCover.Code != http.StatusCreated {
		t.Fatalf("create book with cover: %d %s", createCover.Code, createCover.Body.String())
	}
	cover, _ := decodeJSON(t, createCover)["cover_image"].(string)
	if cover == "" {
		t.Fatal("cover_image empty")
	}

	if rec := doGetHost(t, srv, "example.com", "/uploads/"+cover, nil, ""); rec.Code != http.StatusOK {
		t.Errorf("cover on owning tenant: %d, want 200", rec.Code)
	}
	if rec := doGetHost(t, srv, "b.test", "/uploads/"+cover, nil, ""); rec.Code != http.StatusNotFound {
		t.Errorf("cover on other tenant: %d, want 404", rec.Code)
	}

	digitalFields := map[string]string{
		"title":     "Ebook Alfa",
		"author":    "Penulis",
		"directory": "Umum",
	}
	createEbook := doMultipartHost(t, srv, http.MethodPost, "example.com", "/api/digital-books",
		digitalFields, &filePart{field: "file", filename: "alfa.pdf", data: []byte("%PDF-1.4\nhello")}, tokenA)
	if createEbook.Code != http.StatusCreated {
		t.Fatalf("create digital book: %d %s", createEbook.Code, createEbook.Body.String())
	}
	ebookID := int64(decodeJSON(t, createEbook)["id"].(float64))
	filePath := "/api/digital-books/" + strconv.FormatInt(ebookID, 10) + "/file"

	if rec := doJSONHost(t, srv, http.MethodGet, "example.com", filePath, nil, tokenA); rec.Code != http.StatusOK {
		t.Errorf("ebook file on owning tenant: %d, want 200", rec.Code)
	}
	if rec := doJSONHost(t, srv, http.MethodGet, "b.test", filePath, nil, tokenB); rec.Code != http.StatusNotFound {
		t.Errorf("ebook file on other tenant: %d, want 404", rec.Code)
	}
}
