package router_test

import (
	"net/http"
	"strings"
	"testing"

	"perpus/internal/timeutil"
)

func TestGuestBookPublicSubmission(t *testing.T) {
	srv := newServer(t)

	valid := doJSON(t, srv, http.MethodPost, "/api/guest-books", map[string]any{
		"name":    "Pengunjung",
		"email":   "tamu@example.com",
		"subject": "Saran Fasilitas",
		"message": "Tolong tambah kursi baca.",
	}, "")
	if valid.Code != http.StatusCreated {
		t.Fatalf("submit: %d %s", valid.Code, valid.Body.String())
	}
	entry := decodeJSON(t, valid)
	if entry["is_approved"] != false {
		t.Errorf("new submission should be unapproved, got %v", entry["is_approved"])
	}
	if entry["visit_type"] != "saran" {
		t.Errorf("visit_type = %v, want saran", entry["visit_type"])
	}

	missing := doJSON(t, srv, http.MethodPost, "/api/guest-books", map[string]any{}, "")
	if missing.Code != http.StatusUnprocessableEntity {
		t.Fatalf("missing fields: %d, want 422", missing.Code)
	}
	for _, field := range []string{"name", "email", "subject", "message"} {
		if !hasError(t, missing, field) {
			t.Errorf("expected error for %s", field)
		}
	}
}

func TestGuestBookModeration(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	created := decodeJSON(t, doJSON(t, srv, http.MethodPost, "/api/guest-books", map[string]any{
		"name": "Tamu", "email": "t@example.com", "subject": "Kritik", "message": "Kurang koleksi.",
	}, ""))
	id := itoa(int64(created["id"].(float64)))

	list := doJSON(t, srv, http.MethodGet, "/api/guest-books", nil, token)
	if data, _ := decodeJSON(t, list)["data"].([]any); len(data) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(data))
	}

	approve := doJSON(t, srv, http.MethodPost, "/api/guest-books/"+id+"/approve", nil, token)
	if approve.Code != http.StatusOK || decodeJSON(t, approve)["is_approved"] != true {
		t.Fatalf("approve: %d %s", approve.Code, approve.Body.String())
	}
	reject := doJSON(t, srv, http.MethodPost, "/api/guest-books/"+id+"/reject", nil, token)
	if reject.Code != http.StatusOK || decodeJSON(t, reject)["is_approved"] != false {
		t.Fatalf("reject: %d %s", reject.Code, reject.Body.String())
	}

	missing := doJSON(t, srv, http.MethodPost, "/api/guest-books/9999/approve", nil, token)
	if missing.Code != http.StatusNotFound {
		t.Errorf("approve missing: %d, want 404", missing.Code)
	}
}

func TestVisitCheckInSiswa(t *testing.T) {
	srv := newServer(t)

	rec := doJSON(t, srv, http.MethodPost, "/api/visit-logs", map[string]any{
		"tab":  "siswa",
		"nisn": "0081234001",
	}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("check-in: %d %s", rec.Code, rec.Body.String())
	}
	visit := decodeJSON(t, rec)
	if visit["name"] != "Ahmad Fadhil" {
		t.Errorf("name = %v, want Ahmad Fadhil (resolved from NISN)", visit["name"])
	}

	missing := doJSON(t, srv, http.MethodPost, "/api/visit-logs", map[string]any{"tab": "siswa"}, "")
	if missing.Code != http.StatusUnprocessableEntity || !hasError(t, missing, "nisn") {
		t.Errorf("expected nisn error, got %d %s", missing.Code, missing.Body.String())
	}
}

func TestVisitCheckInUmumAndCheckout(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	rec := doJSON(t, srv, http.MethodPost, "/api/visit-logs", map[string]any{
		"tab":         "umum",
		"name":        "Tamu Umum",
		"institution": "SMP Lain",
		"keterangan":  "Kunjungan studi",
	}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("check-in umum: %d %s", rec.Code, rec.Body.String())
	}
	visit := decodeJSON(t, rec)
	if visit["exit_time"] != nil {
		t.Errorf("new visit should not have exit_time")
	}
	id := itoa(int64(visit["id"].(float64)))

	list := doJSON(t, srv, http.MethodGet, "/api/visit-logs", nil, token)
	if data, _ := decodeJSON(t, list)["data"].([]any); len(data) != 1 {
		t.Fatalf("expected 1 visit log, got %d", len(data))
	}

	out := doJSON(t, srv, http.MethodPost, "/api/visit-logs/"+id+"/checkout", nil, token)
	if out.Code != http.StatusOK {
		t.Fatalf("checkout: %d %s", out.Code, out.Body.String())
	}
	if decodeJSON(t, out)["exit_time"] == nil {
		t.Error("exit_time should be set after checkout")
	}
}

func TestVisitLogRequiresStaffToList(t *testing.T) {
	srv := newServer(t)
	if rec := doJSON(t, srv, http.MethodGet, "/api/visit-logs", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous list: %d, want 401", rec.Code)
	}
}

func TestReportsRender(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	siswa := studentID(t, srv, token, "0081234001")
	createLoan(t, srv, token, siswa, bookIDByTitle(t, srv, token, "Laskar Pelangi"))

	endpoints := []string{
		"/api/reports/loans",
		"/api/reports/returns",
		"/api/reports/fines",
		"/api/reports/inventory",
		"/api/reports/visit",
		"/api/reports/loan-history",
		"/api/reports/loan-history?view=per-buku",
		"/api/reports/loan-history?view=per-hari",
		"/api/reports/loan-history?view=per-siswa",
	}
	for _, endpoint := range endpoints {
		rec := doJSON(t, srv, http.MethodGet, endpoint, nil, token)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: %d %s", endpoint, rec.Code, rec.Body.String())
		}
	}

	loans := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/reports/loans", nil, token))
	if data, _ := loans["data"].([]any); len(data) != 1 {
		t.Errorf("loan report shows %d active loans, want 1", len(data))
	}
	inventory := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/reports/inventory", nil, token))
	if inventory["stats"].(map[string]any)["total"].(float64) != 6 {
		t.Errorf("inventory total = %v, want 6", inventory["stats"])
	}
}

func TestLoanHistoryViews(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	createLoan(t, srv, token, siswa, bookIDByTitle(t, srv, token, "Laskar Pelangi"))

	byUser := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/reports/loan-history?view=per-siswa", nil, token))
	groups, _ := byUser["data"].([]any)
	if len(groups) != 1 {
		t.Fatalf("per-siswa groups = %d, want 1", len(groups))
	}
	if groups[0].(map[string]any)["name"] != "Ahmad Fadhil" {
		t.Errorf("unexpected group: %v", groups[0])
	}

	byBook := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/reports/loan-history?view=per-buku", nil, token))
	if bookGroups, _ := byBook["data"].([]any); len(bookGroups) != 1 {
		t.Errorf("per-buku groups = %d, want 1", len(bookGroups))
	}

	stats := byUser["stats"].(map[string]any)
	if stats["total"].(float64) != 1 || stats["active"].(float64) != 1 {
		t.Errorf("stats wrong: %v", stats)
	}
}

func TestVisitReportAndExport(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	doJSON(t, srv, http.MethodPost, "/api/visit-logs", map[string]any{
		"tab": "umum", "name": "Tamu",
	}, "")

	report := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/reports/visit", nil, token))
	if report["stats"].(map[string]any)["total_check_in"].(float64) != 1 {
		t.Errorf("visit stats wrong: %v", report["stats"])
	}
	today := timeutil.Today()
	if report["date_to"] != today {
		t.Errorf("date_to = %v, want %v", report["date_to"], today)
	}

	export := doJSON(t, srv, http.MethodGet, "/api/reports/visit/export", nil, token)
	if export.Code != http.StatusOK {
		t.Fatalf("export: %d", export.Code)
	}
	if ct := export.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("content-type = %q, want text/csv", ct)
	}
	if cd := export.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") {
		t.Errorf("content-disposition = %q", cd)
	}
	if body := export.Body.String(); !strings.Contains(body, "Tanggal,Check-In,Check-Out") {
		t.Errorf("csv header missing: %q", body)
	}
}

func TestLoanHistoryExportCSV(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	createLoan(t, srv, token, siswa, bookIDByTitle(t, srv, token, "Laskar Pelangi"))

	cases := map[string]string{
		"all":       "ID,Siswa,NISN,Buku",
		"per-buku":  "Buku,Kategori,Total Dipinjam",
		"per-hari":  "Tanggal,Jumlah Pinjam",
		"per-siswa": "Siswa,NISN,Total Pinjam",
	}
	for view, header := range cases {
		rec := doJSON(t, srv, http.MethodGet, "/api/reports/loan-history/export?view="+view, nil, token)
		if rec.Code != http.StatusOK {
			t.Errorf("%s export: %d", view, rec.Code)
			continue
		}
		if !strings.Contains(rec.Body.String(), header) {
			t.Errorf("%s export missing header %q: %q", view, header, rec.Body.String())
		}
	}

	all := doJSON(t, srv, http.MethodGet, "/api/reports/loan-history/export?view=all", nil, token)
	if !strings.Contains(all.Body.String(), "Ahmad Fadhil") {
		t.Errorf("all export missing student: %q", all.Body.String())
	}
}
