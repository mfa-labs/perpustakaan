package router_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestBookImportTemplate(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	rec := doJSON(t, srv, http.MethodGet, "/api/books/import/template", nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("template: %d", rec.Code)
	}
	if !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/csv") {
		t.Errorf("content-type = %q", rec.Header().Get("Content-Type"))
	}
	body := rec.Body.String()
	if !strings.Contains(body, "title,author,publisher,year,isbn,page_count,stock,synopsis,category") {
		t.Errorf("unexpected header: %q", body)
	}

	studentRec := doJSON(t, srv, http.MethodGet, "/api/users/import/template", nil, token)
	if !strings.Contains(studentRec.Body.String(), "nisn,name,email,password") {
		t.Errorf("unexpected student header: %q", studentRec.Body.String())
	}
}

func TestBookImportWithAliasesAndNewCategory(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	before := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/books?per_page=1", nil, token))
	beforeTotal := before["meta"].(map[string]any)["total"].(float64)

	csvBody := "judul,pengarang,penerbit,tahun,stok,kategori\n" +
		"Buku Impor,Penulis Impor,Penerbit Impor,2019,4,Kategori Baru\n" +
		",Tanpa Judul,Penerbit,2019,1,Lain\n"

	rec := doMultipart(t, srv, http.MethodPost, "/api/books/import", nil,
		&filePart{field: "csv_file", filename: "buku.csv", data: []byte(csvBody)}, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("import: %d %s", rec.Code, rec.Body.String())
	}
	body := decodeJSON(t, rec)
	if body["success_count"].(float64) != 1 {
		t.Errorf("success_count = %v, want 1", body["success_count"])
	}
	if body["total_rows"].(float64) != 2 {
		t.Errorf("total_rows = %v, want 2", body["total_rows"])
	}
	if errors, _ := body["errors"].([]any); len(errors) != 1 {
		t.Errorf("expected 1 row error, got %v", body["errors"])
	}

	// The unknown category was created on the fly.
	categories := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/categories?per_page=100", nil, token))
	found := false
	for _, item := range categories["data"].([]any) {
		if item.(map[string]any)["name"] == "Kategori Baru" {
			found = true
		}
	}
	if !found {
		t.Error("expected import to create the missing category")
	}

	after := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/books?per_page=1", nil, token))
	afterTotal := after["meta"].(map[string]any)["total"].(float64)
	if afterTotal != beforeTotal+1 {
		t.Errorf("book total = %v, want %v", afterTotal, beforeTotal+1)
	}
}

func TestBookImportStoresPageCount(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	csvBody := "title,author,publisher,year,isbn,page_count,stock,category\n" +
		"Buku Berhalaman,Penulis,Penerbit,2019,,529,2,Novel\n" +
		"Buku Tanpa Halaman,Penulis,Penerbit,2019,,,2,Novel\n"

	rec := doMultipart(t, srv, http.MethodPost, "/api/books/import", nil,
		&filePart{field: "csv_file", filename: "buku.csv", data: []byte(csvBody)}, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("import: %d %s", rec.Code, rec.Body.String())
	}
	if got := decodeJSON(t, rec)["success_count"].(float64); got != 2 {
		t.Fatalf("success_count = %v, want 2", got)
	}

	pageCountFor := func(title string) any {
		t.Helper()
		list := decodeJSON(t, doGet(t, srv, "/api/books", map[string]string{"search": title}, token))
		data, _ := list["data"].([]any)
		if len(data) != 1 {
			t.Fatalf("%s: got %d results, want 1", title, len(data))
		}
		return data[0].(map[string]any)["page_count"]
	}

	if got := pageCountFor("Buku Berhalaman"); got != float64(529) {
		t.Errorf("page_count = %v, want 529", got)
	}
	if got := pageCountFor("Buku Tanpa Halaman"); got != nil {
		t.Errorf("page_count = %v, want null", got)
	}
}

func TestBookImportAcceptsHalamanAlias(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	csvBody := "judul,pengarang,penerbit,tahun,halaman,stok,kategori\n" +
		"Buku Alias,Penulis,Penerbit,2019,321,2,Novel\n"

	rec := doMultipart(t, srv, http.MethodPost, "/api/books/import", nil,
		&filePart{field: "csv_file", filename: "buku.csv", data: []byte(csvBody)}, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("import: %d %s", rec.Code, rec.Body.String())
	}

	list := decodeJSON(t, doGet(t, srv, "/api/books", map[string]string{"search": "Buku Alias"}, token))
	data, _ := list["data"].([]any)
	if len(data) != 1 {
		t.Fatalf("got %d results, want 1", len(data))
	}
	if got := data[0].(map[string]any)["page_count"]; got != float64(321) {
		t.Errorf("page_count = %v, want 321", got)
	}
}

func TestStudentImportSkipsDuplicatesAndDefaults(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	csvBody := "nisn,name,email,password\n" +
		"0099000001,Siswa Baru,,\n" + // defaults email and password
		"0081234001,Duplikat,dup@siswa.sch.id,password\n" + // duplicate NISN
		",Tanpa NISN,,password\n" // missing NISN

	rec := doMultipart(t, srv, http.MethodPost, "/api/users/import", nil,
		&filePart{field: "csv_file", filename: "siswa.csv", data: []byte(csvBody)}, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("import: %d %s", rec.Code, rec.Body.String())
	}
	body := decodeJSON(t, rec)
	if body["success_count"].(float64) != 1 {
		t.Errorf("success_count = %v, want 1", body["success_count"])
	}
	errors, _ := body["errors"].([]any)
	if len(errors) != 2 {
		t.Errorf("expected 2 row errors, got %v", body["errors"])
	}

	// The imported student can log in with the default password.
	tokenForNew := login(t, srv, "0099000001", "password")
	if tokenForNew == "" {
		t.Error("imported student should be able to log in")
	}
}

func TestImportRejectsBadFile(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	missing := doMultipart(t, srv, http.MethodPost, "/api/books/import", nil, nil, token)
	if missing.Code != http.StatusUnprocessableEntity {
		t.Errorf("missing file: %d, want 422", missing.Code)
	}

	wrongExt := doMultipart(t, srv, http.MethodPost, "/api/books/import", nil,
		&filePart{field: "csv_file", filename: "buku.pdf", data: []byte("not csv")}, token)
	if wrongExt.Code != http.StatusUnprocessableEntity || !hasError(t, wrongExt, "csv_file") {
		t.Errorf("wrong extension: %d %s", wrongExt.Code, wrongExt.Body.String())
	}
}

func TestImportRequiresStaff(t *testing.T) {
	srv := newServer(t)
	siswa := login(t, srv, "0081234001", "password")
	rec := doMultipart(t, srv, http.MethodPost, "/api/books/import", nil,
		&filePart{field: "csv_file", filename: "b.csv", data: []byte("title\nx\n")}, siswa)
	if rec.Code != http.StatusForbidden {
		t.Errorf("siswa import: %d, want 403", rec.Code)
	}
}
