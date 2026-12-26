package router_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

var pdfBytes = append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte("A"), 256)...)

func TestDigitalBooksRequireAuthentication(t *testing.T) {
	srv := newServer(t)
	for _, path := range []string{
		"/api/digital-books",
		"/api/digital-books/directories",
	} {
		rec := doJSON(t, srv, http.MethodGet, path, nil, "")
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want 401", path, rec.Code)
		}
	}
}

func TestDigitalBooksUploadListDirectoriesAndDownload(t *testing.T) {
	srv := newServer(t)
	staff := staffToken(t, srv)
	student := login(t, srv, "0081234001", "password")

	create := func(title, directory string) map[string]any {
		t.Helper()
		rec := doMultipart(t, srv, http.MethodPost, "/api/digital-books", map[string]string{
			"title":       title,
			"author":      "Penulis",
			"directory":   directory,
			"description": "Deskripsi " + title,
		}, &filePart{field: "file", filename: "buku.pdf", data: pdfBytes}, staff)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: %d %s", title, rec.Code, rec.Body.String())
		}
		return decodeJSON(t, rec)
	}

	first := create("Buku Pertama", "Buku Pelajaran")
	create("Buku Kedua", "Sastra")

	if first["directory"] != "Buku Pelajaran" {
		t.Errorf("directory = %v", first["directory"])
	}
	if first["mime_type"] != "application/pdf" {
		t.Errorf("mime_type = %v", first["mime_type"])
	}
	if first["file_size"].(float64) != float64(len(pdfBytes)) {
		t.Errorf("file_size = %v, want %d", first["file_size"], len(pdfBytes))
	}

	// A student can browse the directories and the list.
	dirs := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/digital-books/directories", nil, student))
	dirData, _ := dirs["data"].([]any)
	foundUploaded := false
	for _, item := range dirData {
		entry := item.(map[string]any)
		if entry["name"] == "Buku Pelajaran" && entry["count"].(float64) == 1 {
			foundUploaded = true
		}
	}
	if !foundUploaded {
		t.Fatalf("uploaded directory missing from %v", dirs)
	}

	list := decodeJSON(t, doGet(t, srv, "/api/digital-books", map[string]string{
		"directory": "Buku Pelajaran",
	}, student))
	items, _ := list["data"].([]any)
	if len(items) != 1 {
		t.Fatalf("filtered list = %d items, want 1", len(items))
	}
	if items[0].(map[string]any)["title"] != "Buku Pertama" {
		t.Errorf("title = %v", items[0].(map[string]any)["title"])
	}

	// The student can read the file inline with the bearer token, never as an
	// attachment even when a download query is requested.
	id := int(first["id"].(float64))
	rec := doJSON(t, srv, http.MethodGet, "/api/digital-books/"+strconv.Itoa(id)+"/file?download=1", nil, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("read: %d %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Errorf("content-type = %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); cd != "inline" {
		t.Errorf("content-disposition = %q, want inline", cd)
	}
	if !bytes.Equal(rec.Body.Bytes(), pdfBytes) {
		t.Error("served bytes differ from uploaded file")
	}

	// E-book files are not exposed through the static uploads route.
	static := doJSON(t, srv, http.MethodGet, "/uploads/ebooks/book.pdf", nil, "")
	if static.Code != http.StatusNotFound {
		t.Errorf("static ebook access status = %d, want 404", static.Code)
	}

	// The student cannot upload.
	forbidden := doMultipart(t, srv, http.MethodPost, "/api/digital-books", map[string]string{
		"title": "Dilarang", "author": "Siswa",
	}, &filePart{field: "file", filename: "buku.pdf", data: pdfBytes}, student)
	if forbidden.Code != http.StatusForbidden {
		t.Errorf("student upload status = %d, want 403", forbidden.Code)
	}
}

func TestDigitalBooksUpdateAndDelete(t *testing.T) {
	srv := newServer(t)
	staff := staffToken(t, srv)

	rec := doMultipart(t, srv, http.MethodPost, "/api/digital-books", map[string]string{
		"title": "Judul Awal", "author": "Penulis", "directory": "Umum",
	}, &filePart{field: "file", filename: "awal.pdf", data: pdfBytes}, staff)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	book := decodeJSON(t, rec)
	id := strconv.Itoa(int(book["id"].(float64)))
	oldPath := book["file_name"].(string)

	update := doMultipart(t, srv, http.MethodPut, "/api/digital-books/"+id, map[string]string{
		"title": "Judul Baru", "author": "Penulis Baru", "directory": "Referensi",
	}, nil, staff)
	if update.Code != http.StatusOK {
		t.Fatalf("update: %d %s", update.Code, update.Body.String())
	}
	updated := decodeJSON(t, update)
	if updated["title"] != "Judul Baru" || updated["directory"] != "Referensi" {
		t.Errorf("updated = %v", updated)
	}
	if updated["file_name"] != oldPath {
		t.Errorf("file_name changed without uploading a new file: %v", updated["file_name"])
	}

	if rec := doJSON(t, srv, http.MethodDelete, "/api/digital-books/"+id, nil, staff); rec.Code != http.StatusOK {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doJSON(t, srv, http.MethodGet, "/api/digital-books/"+id, nil, staff); rec.Code != http.StatusNotFound {
		t.Errorf("get after delete status = %d, want 404", rec.Code)
	}
}

func TestDigitalBooksRejectInvalidFile(t *testing.T) {
	srv := newServer(t)
	staff := staffToken(t, srv)

	rec := doMultipart(t, srv, http.MethodPost, "/api/digital-books", map[string]string{
		"title": "Bukan PDF", "author": "Penulis",
	}, &filePart{field: "file", filename: "buku.pdf", data: []byte("bukan pdf")}, staff)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	if !hasError(t, rec, "file") {
		t.Errorf("expected a file validation error, got %s", rec.Body.String())
	}

	// A missing file is also rejected.
	rec = doMultipart(t, srv, http.MethodPost, "/api/digital-books", map[string]string{
		"title": "Tanpa Berkas", "author": "Penulis",
	}, nil, staff)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("missing file status = %d, want 422", rec.Code)
	}
	if !hasError(t, rec, "file") {
		t.Errorf("expected a file validation error, got %s", rec.Body.String())
	}
}

func TestDigitalBooksLinkEntry(t *testing.T) {
	srv := newServer(t)
	staff := staffToken(t, srv)
	student := login(t, srv, "0081234001", "password")

	rec := doMultipart(t, srv, http.MethodPost, "/api/digital-books", map[string]string{
		"title":     "Buku Sekolah Elektronik",
		"author":    "Kemendikdasmen",
		"directory": "Direktori Uji Tautan",
		"url":       "https://buku.kemendikdasmen.go.id/",
	}, nil, staff)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create link: %d %s", rec.Code, rec.Body.String())
	}
	book := decodeJSON(t, rec)
	if book["url"] != "https://buku.kemendikdasmen.go.id/" {
		t.Errorf("url = %v", book["url"])
	}
	if book["file_name"] != "" {
		t.Errorf("file_name = %v, want empty", book["file_name"])
	}
	id := strconv.Itoa(int(book["id"].(float64)))

	// A link entry has no file to stream.
	if rec := doJSON(t, srv, http.MethodGet, "/api/digital-books/"+id+"/file", nil, student); rec.Code != http.StatusNotFound {
		t.Errorf("file status for link = %d, want 404", rec.Code)
	}

	// Students can list link entries.
	list := decodeJSON(t, doGet(t, srv, "/api/digital-books", map[string]string{
		"directory": "Direktori Uji Tautan",
	}, student))
	items, _ := list["data"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["url"] != "https://buku.kemendikdasmen.go.id/" {
		t.Errorf("list = %v", list)
	}

	// Invalid schemes are rejected.
	invalid := doMultipart(t, srv, http.MethodPost, "/api/digital-books", map[string]string{
		"title": "Tautan Salah", "author": "Penulis", "url": "javascript:alert(1)",
	}, nil, staff)
	if invalid.Code != http.StatusUnprocessableEntity || !hasError(t, invalid, "url") {
		t.Errorf("invalid url: %d %s", invalid.Code, invalid.Body.String())
	}
}

func TestPublicDigitalBooksSearch(t *testing.T) {
	srv := newServer(t)
	staff := staffToken(t, srv)

	uploaded := doMultipart(t, srv, http.MethodPost, "/api/digital-books", map[string]string{
		"title":       "Buku Publik Berkas",
		"author":      "Penulis Publik",
		"directory":   "Direktori Publik",
		"description": "Deskripsi publik",
	}, &filePart{field: "file", filename: "publik.pdf", data: pdfBytes}, staff)
	if uploaded.Code != http.StatusCreated {
		t.Fatalf("create uploaded: %d %s", uploaded.Code, uploaded.Body.String())
	}
	uploadedBook := decodeJSON(t, uploaded)

	linked := doMultipart(t, srv, http.MethodPost, "/api/digital-books", map[string]string{
		"title":     "Buku Publik Tautan",
		"author":    "Penulis Publik",
		"directory": "Direktori Publik",
		"url":       "https://contoh.test/buku.pdf",
	}, nil, staff)
	if linked.Code != http.StatusCreated {
		t.Fatalf("create link: %d %s", linked.Code, linked.Body.String())
	}

	// The public list is readable without a token and filters by search and
	// directory.
	rec := doGet(t, srv, "/api/public/digital-books", map[string]string{
		"search":    "Buku Publik",
		"directory": "Direktori Publik",
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public list: %d %s", rec.Code, rec.Body.String())
	}
	list := decodeJSON(t, rec)
	items, _ := list["data"].([]any)
	if len(items) != 2 {
		t.Fatalf("public list = %d items, want 2", len(items))
	}
	linkFlags := 0
	for _, item := range items {
		book := item.(map[string]any)
		if _, ok := book["url"]; ok {
			t.Errorf("public list exposes url: %v", book)
		}
		if _, ok := book["file_path"]; ok {
			t.Errorf("public list exposes file_path: %v", book)
		}
		if _, ok := book["uploaded_by"]; ok {
			t.Errorf("public list exposes uploaded_by: %v", book)
		}
		if book["is_link"] == true {
			linkFlags++
		}
	}
	if linkFlags != 1 {
		t.Errorf("is_link count = %d, want 1", linkFlags)
	}

	// Public directories need no token either.
	dirs := decodeJSON(t, doGet(t, srv, "/api/public/digital-books/directories", nil, ""))
	dirData, _ := dirs["data"].([]any)
	found := false
	for _, item := range dirData {
		entry := item.(map[string]any)
		if entry["name"] == "Direktori Publik" && entry["count"].(float64) == 2 {
			found = true
		}
	}
	if !found {
		t.Fatalf("public directories missing Direktori Publik: %v", dirs)
	}

	// Reading the stored file still requires authentication.
	id := strconv.Itoa(int(uploadedBook["id"].(float64)))
	if read := doJSON(t, srv, http.MethodGet, "/api/digital-books/"+id+"/file", nil, ""); read.Code != http.StatusUnauthorized {
		t.Errorf("unauthenticated read status = %d, want 401", read.Code)
	}

	// The public page is served.
	page := httptest.NewRequest(http.MethodGet, "/buku-digital", nil)
	pageRec := httptest.NewRecorder()
	srv.ServeHTTP(pageRec, page)
	if pageRec.Code != http.StatusOK {
		t.Errorf("public page status = %d, want 200", pageRec.Code)
	}
}

func TestDigitalBooksPage(t *testing.T) {
	srv := newServer(t)
	req := httptest.NewRequest(http.MethodGet, "/app/digital-books", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("page status = %d, want 200", rec.Code)
	}
}
