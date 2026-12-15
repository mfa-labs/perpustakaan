package router_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestPublicPagesRender(t *testing.T) {
	srv := newServer(t)
	pages := []string{
		"/", "/katalog", "/katalog/1", "/statistik", "/pojok-literasi",
		"/pojok-literasi/kirim", "/pojok-literasi/1", "/sop", "/profil",
		"/struktur-organisasi", "/faq",
		"/pengumuman", "/pengumuman/1", "/hubungi-kami", "/log-kunjungan",
	}
	for _, page := range pages {
		rec := doJSON(t, srv, http.MethodGet, page, nil, "")
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s: %d", page, rec.Code)
		}
	}
}

func TestPublicKatalogOnlyInStock(t *testing.T) {
	srv, db := newServerWithDB(t)
	if _, err := db.Exec(`UPDATE books SET stock = 0 WHERE title = 'Bumi Manusia'`); err != nil {
		t.Fatal(err)
	}

	rec := doJSON(t, srv, http.MethodGet, "/api/public/katalog?per_page=100", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("katalog: %d", rec.Code)
	}
	data, _ := decodeJSON(t, rec)["data"].([]any)
	for _, item := range data {
		if item.(map[string]any)["title"] == "Bumi Manusia" {
			t.Error("out-of-stock book should not appear in the public catalogue")
		}
	}
}

func TestPublicLiteraryOnlyApproved(t *testing.T) {
	srv, db := newServerWithDB(t)
	if _, err := db.Exec(`UPDATE literary_works SET is_approved = 0 WHERE title = 'Senja di Pantai'`); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := db.QueryRow(`SELECT id FROM literary_works WHERE title = 'Senja di Pantai'`).Scan(&id); err != nil {
		t.Fatal(err)
	}

	rec := doJSON(t, srv, http.MethodGet, "/api/public/literary-works?per_page=100", nil, "")
	data, _ := decodeJSON(t, rec)["data"].([]any)
	for _, item := range data {
		if item.(map[string]any)["title"] == "Senja di Pantai" {
			t.Error("unapproved work should not be listed publicly")
		}
	}

	detail := doJSON(t, srv, http.MethodGet, "/api/public/literary-works/"+itoa(id), nil, "")
	if detail.Code != http.StatusNotFound {
		t.Errorf("unapproved detail: %d, want 404", detail.Code)
	}
}

func TestPublicSubmitWork(t *testing.T) {
	srv := newServer(t)

	valid := doJSON(t, srv, http.MethodPost, "/api/public/literary-works", map[string]any{
		"author_name":  "Siswa Baru",
		"author_class": "VII A",
		"title":        "Karyaku",
		"category":     "puisi",
		"content":      "Baris satu\nBaris dua",
	}, "")
	if valid.Code != http.StatusCreated {
		t.Fatalf("submit: %d %s", valid.Code, valid.Body.String())
	}
	body := decodeJSON(t, valid)
	work := body["work"].(map[string]any)
	if work["is_approved"] != false {
		t.Error("submitted work should be pending approval")
	}
	if work["excerpt"] == nil || work["excerpt"] == "" {
		t.Error("expected an auto-generated excerpt")
	}

	missing := doJSON(t, srv, http.MethodPost, "/api/public/literary-works", map[string]any{}, "")
	if missing.Code != http.StatusUnprocessableEntity {
		t.Errorf("missing fields: %d, want 422", missing.Code)
	}
}

func TestLiteraryWorkAdminWorkflow(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	create := doJSON(t, srv, http.MethodPost, "/api/literary-works", map[string]any{
		"author_name": "Penulis", "title": "Judul", "category": "esai", "content": "Isi karya.",
	}, token)
	if create.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	id := itoa(int64(decodeJSON(t, create)["id"].(float64)))

	approve := doJSON(t, srv, http.MethodPost, "/api/literary-works/"+id+"/approve", nil, token)
	if approve.Code != http.StatusOK {
		t.Fatalf("approve: %d", approve.Code)
	}
	approved := decodeJSON(t, approve)
	if approved["is_approved"] != true || approved["published_at"] == nil {
		t.Errorf("approve should publish: %s", approve.Body.String())
	}

	feature := doJSON(t, srv, http.MethodPost, "/api/literary-works/"+id+"/feature", nil, token)
	if feature.Code != http.StatusOK || decodeJSON(t, feature)["is_featured"] != true {
		t.Errorf("feature: %d %s", feature.Code, feature.Body.String())
	}
	toggle := doJSON(t, srv, http.MethodPost, "/api/literary-works/"+id+"/feature", nil, token)
	if decodeJSON(t, toggle)["is_featured"] != false {
		t.Errorf("feature should toggle: %s", toggle.Body.String())
	}

	update := doJSON(t, srv, http.MethodPut, "/api/literary-works/"+id, map[string]any{
		"author_name": "Penulis", "title": "Judul Baru", "category": "artikel", "content": "Isi baru.",
	}, token)
	if update.Code != http.StatusOK || decodeJSON(t, update)["title"] != "Judul Baru" {
		t.Fatalf("update: %d %s", update.Code, update.Body.String())
	}

	remove := doJSON(t, srv, http.MethodDelete, "/api/literary-works/"+id, nil, token)
	if remove.Code != http.StatusOK {
		t.Fatalf("delete: %d", remove.Code)
	}
}

func TestLiteraryWorksRequireAdmin(t *testing.T) {
	srv := newServer(t)
	pustakawan := login(t, srv, "pustakawan@perpus.sch.id", "password")
	if rec := doJSON(t, srv, http.MethodGet, "/api/literary-works", nil, pustakawan); rec.Code != http.StatusForbidden {
		t.Errorf("pustakawan: %d, want 403", rec.Code)
	}
}

func TestAnnouncementWorkflow(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	create := doJSON(t, srv, http.MethodPost, "/api/announcements", map[string]any{
		"title": "Pengumuman Baru", "content": "Isi pengumuman.", "is_published": false,
	}, token)
	if create.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	created := decodeJSON(t, create)
	id := itoa(int64(created["id"].(float64)))
	if created["is_published"] != false {
		t.Error("should start as draft")
	}

	// A draft must not appear publicly or resolve on the public detail endpoint.
	publicList := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/public/announcements", nil, ""))
	for _, item := range publicList["data"].([]any) {
		if item.(map[string]any)["title"] == "Pengumuman Baru" {
			t.Error("draft announcement leaked to the public list")
		}
	}
	if rec := doJSON(t, srv, http.MethodGet, "/api/public/announcements/"+id, nil, ""); rec.Code != http.StatusNotFound {
		t.Errorf("draft detail: %d, want 404", rec.Code)
	}

	publish := doJSON(t, srv, http.MethodPost, "/api/announcements/"+id+"/publish", nil, token)
	if publish.Code != http.StatusOK || decodeJSON(t, publish)["is_published"] != true {
		t.Fatalf("publish: %d %s", publish.Code, publish.Body.String())
	}
	if rec := doJSON(t, srv, http.MethodGet, "/api/public/announcements/"+id, nil, ""); rec.Code != http.StatusOK {
		t.Errorf("published detail: %d, want 200", rec.Code)
	}
}

func TestPublicOrganization(t *testing.T) {
	srv := newServer(t)

	body := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/public/organization", nil, ""))
	nodes, _ := body["nodes"].([]any)
	if len(nodes) != 1 {
		t.Fatalf("nodes = %v, want a single root", body["nodes"])
	}
	root := nodes[0].(map[string]any)
	if root["position"] != "Kepala Sekolah" {
		t.Errorf("root position = %v", root["position"])
	}
	children, _ := root["children"].([]any)
	if len(children) != 2 {
		t.Fatalf("children = %v, want 2", root["children"])
	}
	if children[1].(map[string]any)["position"] != "Kepala Perpustakaan" {
		t.Errorf("second child = %v", children[1])
	}
	units, _ := children[1].(map[string]any)["children"].([]any)
	if len(units) != 4 {
		t.Errorf("library units = %v, want 4", units)
	}
	if signature, _ := body["signature"].(string); !strings.Contains(signature, "Kepala Perpustakaan") {
		t.Errorf("signature = %q", body["signature"])
	}
}

func TestPublicOrganizationHandlesEmptySetting(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	if rec := doJSON(t, srv, http.MethodPut, "/api/settings", map[string]any{
		"organization_content":   "",
		"organization_signature": "",
	}, token); rec.Code != http.StatusOK {
		t.Fatalf("update settings: %d %s", rec.Code, rec.Body.String())
	}

	rec := doJSON(t, srv, http.MethodGet, "/api/public/organization", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("organization: %d", rec.Code)
	}
	body := decodeJSON(t, rec)
	nodes, ok := body["nodes"].([]any)
	if !ok || len(nodes) != 0 {
		t.Errorf("nodes = %v, want empty array", body["nodes"])
	}
}

func TestSettingsReadAndUpdate(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	read := doJSON(t, srv, http.MethodGet, "/api/settings", nil, token)
	if read.Code != http.StatusOK {
		t.Fatalf("read: %d", read.Code)
	}
	settings := decodeJSON(t, read)
	if settings["max_borrow"] != "3" || settings["fine_per_day"] != "500" {
		t.Errorf("unexpected defaults: %v", settings)
	}

	update := doJSON(t, srv, http.MethodPut, "/api/settings", map[string]any{
		"library_name": "Perpustakaan Uji",
		"max_borrow":   "5",
		"loan_days":    "10",
		"faq_items": []map[string]string{
			{"question": "Q1", "answer": "A1"},
		},
	}, token)
	if update.Code != http.StatusOK {
		t.Fatalf("update: %d %s", update.Code, update.Body.String())
	}

	// The FAQ round-trips through the public endpoint as JSON.
	faq := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/public/faq", nil, ""))
	items, _ := faq["data"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["question"] != "Q1" {
		t.Errorf("faq not stored: %v", faq["data"])
	}

	// Changing a rule takes effect for new loans.
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")
	siswa := studentID(t, srv, token, "0081234001")
	rec := createLoan(t, srv, token, siswa, book)
	if rec.Code != http.StatusCreated {
		t.Fatalf("loan: %d %s", rec.Code, rec.Body.String())
	}
	created := firstLoan(t, rec)
	if created["due_date"] == created["loan_date"] {
		t.Error("due date should be set")
	}
}

func TestPustakawanCannotUpdateSettings(t *testing.T) {
	srv := newServer(t)
	token := login(t, srv, "pustakawan@perpus.sch.id", "password")
	rec := doJSON(t, srv, http.MethodPut, "/api/settings", map[string]any{"library_name": "X"}, token)
	if rec.Code != http.StatusForbidden {
		t.Errorf("pustakawan settings write: %d, want 403", rec.Code)
	}
}

func TestPublicSOPAndProfilParsing(t *testing.T) {
	srv := newServer(t)

	sop := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/public/sop", nil, ""))
	sections, _ := sop["sections"].([]any)
	if len(sections) == 0 {
		t.Fatal("expected SOP sections")
	}
	first := sections[0].(map[string]any)
	if first["title"] != "Peminjaman Buku" {
		t.Errorf("first section = %v, want Peminjaman Buku", first["title"])
	}
	if first["icon"] != "📖" {
		t.Errorf("icon = %v, want 📖", first["icon"])
	}

	profil := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/public/profil", nil, ""))
	profileSections, _ := profil["sections"].([]any)
	if len(profileSections) == 0 {
		t.Fatal("expected profile sections")
	}
	if profileSections[0].(map[string]any)["type"] != "visi" {
		t.Errorf("first profile section type = %v, want visi", profileSections[0].(map[string]any)["type"])
	}
	if profil["settings"].(map[string]any)["library_name"] == "" {
		t.Error("expected library name in profile payload")
	}
}

func TestPageVisitTracking(t *testing.T) {
	srv := newServer(t)

	before := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/public/statistik", nil, ""))
	beforeToday := before["page_visits"].(map[string]any)["today"].(float64)

	if rec := doJSON(t, srv, http.MethodPost, "/api/page-visits", map[string]any{"path": "/katalog"}, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("record visit: %d", rec.Code)
	}
	invalid := doJSON(t, srv, http.MethodPost, "/api/page-visits", map[string]any{"path": "katalog"}, "")
	if invalid.Code != http.StatusBadRequest {
		t.Errorf("relative path: %d, want 400", invalid.Code)
	}

	after := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/public/statistik", nil, ""))
	afterToday := after["page_visits"].(map[string]any)["today"].(float64)
	if afterToday != beforeToday+1 {
		t.Errorf("today page visits = %v, want %v", afterToday, beforeToday+1)
	}
}

func TestPublicStatistikShape(t *testing.T) {
	srv := newServer(t)
	rec := doJSON(t, srv, http.MethodGet, "/api/public/statistik", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("statistik: %d", rec.Code)
	}
	body := decodeJSON(t, rec)
	for _, key := range []string{"page_visits", "visits", "loans", "collection", "popular_categories", "popular_books", "latest_books"} {
		if _, ok := body[key]; !ok {
			t.Errorf("statistik missing key %s", key)
		}
	}
	if strings.TrimSpace(rec.Body.String()) == "" {
		t.Error("empty body")
	}
}
