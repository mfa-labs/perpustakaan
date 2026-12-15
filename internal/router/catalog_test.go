package router_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// staffToken logs in as the seeded administrator.
func staffToken(t *testing.T, srv http.Handler) string {
	t.Helper()
	return login(t, srv, "admin@perpus.sch.id", "password")
}

func firstCategoryID(t *testing.T, srv http.Handler, token string) string {
	t.Helper()
	rec := doJSON(t, srv, http.MethodGet, "/api/categories?per_page=5", nil, token)
	body := decodeJSON(t, rec)
	data, _ := body["data"].([]any)
	if len(data) == 0 {
		t.Fatal("no seeded categories")
	}
	return strconv.Itoa(int(data[0].(map[string]any)["id"].(float64)))
}

func validBookFields(t *testing.T, srv http.Handler, token string) map[string]string {
	t.Helper()
	return map[string]string{
		"title":      "Buku Uji",
		"author":     "Penulis Uji",
		"publisher":  "Penerbit Uji",
		"year":       "2020",
		"isbn":       "978-000-0000-00-1",
		"language":   "Indonesia",
		"stock":      "2",
		"categoryId": firstCategoryID(t, srv, token),
	}
}

func TestCategoriesRequireStaff(t *testing.T) {
	srv := newServer(t)
	if rec := doJSON(t, srv, http.MethodGet, "/api/categories", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous: %d, want 401", rec.Code)
	}
	siswa := login(t, srv, "0081234001", "password")
	if rec := doJSON(t, srv, http.MethodGet, "/api/categories", nil, siswa); rec.Code != http.StatusForbidden {
		t.Errorf("siswa: %d, want 403", rec.Code)
	}
}

func TestCategoryLifecycle(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	create := doJSON(t, srv, http.MethodPost, "/api/categories", map[string]any{
		"name":        "Teknologi",
		"description": "Buku teknologi",
	}, token)
	if create.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	created := decodeJSON(t, create)
	id := int64(created["id"].(float64))
	if created["slug"] != "teknologi" {
		t.Errorf("slug = %v, want teknologi", created["slug"])
	}

	update := doJSON(t, srv, http.MethodPut, "/api/categories/"+strconv.FormatInt(id, 10), map[string]any{
		"name":        "Teknologi Informasi",
		"description": "Diperbarui",
	}, token)
	if update.Code != http.StatusOK || decodeJSON(t, update)["name"] != "Teknologi Informasi" {
		t.Fatalf("update: %d %s", update.Code, update.Body.String())
	}

	remove := doJSON(t, srv, http.MethodDelete, "/api/categories/"+strconv.FormatInt(id, 10), nil, token)
	if remove.Code != http.StatusOK {
		t.Fatalf("delete: %d %s", remove.Code, remove.Body.String())
	}
	missing := doJSON(t, srv, http.MethodDelete, "/api/categories/"+strconv.FormatInt(id, 10), nil, token)
	if missing.Code != http.StatusNotFound {
		t.Errorf("second delete: %d, want 404", missing.Code)
	}
}

func TestCategoryRequiresName(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	rec := doJSON(t, srv, http.MethodPost, "/api/categories", map[string]any{"name": ""}, token)
	if rec.Code != http.StatusUnprocessableEntity || !hasError(t, rec, "name") {
		t.Errorf("expected name error, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestDeletingCategoryCascadesToBooks(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	create := doJSON(t, srv, http.MethodPost, "/api/categories", map[string]any{"name": "Sementara"}, token)
	id := int64(decodeJSON(t, create)["id"].(float64))
	idStr := strconv.FormatInt(id, 10)

	createBook := doMultipart(t, srv, http.MethodPost, "/api/books", map[string]string{
		"title":      "Buku Sementara",
		"author":     "X",
		"publisher":  "Y",
		"year":       "2021",
		"isbn":       "978-000-0000-99-9",
		"language":   "Indonesia",
		"stock":      "1",
		"categoryId": idStr,
	}, nil, token)
	if createBook.Code != http.StatusCreated {
		t.Fatalf("create book: %d %s", createBook.Code, createBook.Body.String())
	}

	if rec := doJSON(t, srv, http.MethodDelete, "/api/categories/"+idStr, nil, token); rec.Code != http.StatusOK {
		t.Fatalf("delete category: %d", rec.Code)
	}

	list := doGet(t, srv, "/api/books", map[string]string{"search": "Buku Sementara"}, token)
	body := decodeJSON(t, list)
	data, _ := body["data"].([]any)
	if len(data) != 0 {
		t.Errorf("expected books to cascade-delete, found %d", len(data))
	}
}

func TestBookLifecycleWithCover(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	create := doMultipart(t, srv, http.MethodPost, "/api/books", validBookFields(t, srv, token),
		&filePart{field: "coverImage", filename: "cover.png", data: pngHeader}, token)
	if create.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	book := decodeJSON(t, create)
	id := int64(book["id"].(float64))
	cover, _ := book["cover_image"].(string)
	if !strings.HasPrefix(cover, "covers/") {
		t.Fatalf("cover_image = %v, want covers/ prefix", book["cover_image"])
	}
	if book["available_stock"].(float64) != 2 {
		t.Errorf("available_stock = %v, want 2", book["available_stock"])
	}

	// The cover is served from the uploads directory.
	rec := doJSON(t, srv, http.MethodGet, "/uploads/"+cover, nil, "")
	if rec.Code != http.StatusOK {
		t.Errorf("cover fetch: %d, want 200", rec.Code)
	}

	list := doGet(t, srv, "/api/books", map[string]string{"search": "Buku Uji"}, token)
	if data, _ := decodeJSON(t, list)["data"].([]any); len(data) != 1 {
		t.Fatalf("search found %d books, want 1", len(data))
	}

	fields := validBookFields(t, srv, token)
	fields["title"] = "Buku Uji Edisi Kedua"
	fields["stock"] = "5"
	update := doMultipart(t, srv, http.MethodPut, "/api/books/"+strconv.FormatInt(id, 10), fields, nil, token)
	if update.Code != http.StatusOK {
		t.Fatalf("update: %d %s", update.Code, update.Body.String())
	}
	updated := decodeJSON(t, update)
	if updated["title"] != "Buku Uji Edisi Kedua" || updated["stock"].(float64) != 5 {
		t.Errorf("update did not apply: %s", update.Body.String())
	}
	if updated["cover_image"] != cover {
		t.Errorf("cover should be preserved, got %v want %v", updated["cover_image"], cover)
	}

	remove := doJSON(t, srv, http.MethodDelete, "/api/books/"+strconv.FormatInt(id, 10), nil, token)
	if remove.Code != http.StatusOK {
		t.Fatalf("delete: %d", remove.Code)
	}
}

func TestBookValidation(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	rec := doMultipart(t, srv, http.MethodPost, "/api/books", map[string]string{
		"title":      "",
		"author":     "",
		"publisher":  "",
		"year":       "1800",
		"isbn":       "",
		"language":   "",
		"stock":      "-1",
		"categoryId": "99999",
	}, nil, token)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422", rec.Code)
	}
	for _, field := range []string{"title", "author", "publisher", "year", "language", "stock", "categoryId"} {
		if !hasError(t, rec, field) {
			t.Errorf("expected error for %s in %s", field, rec.Body.String())
		}
	}
}

func TestBookISBNIsOptional(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	fields := validBookFields(t, srv, token)
	fields["isbn"] = ""
	first := doMultipart(t, srv, http.MethodPost, "/api/books", fields, nil, token)
	if first.Code != http.StatusCreated {
		t.Fatalf("book without isbn: %d %s", first.Code, first.Body.String())
	}
	if got := decodeJSON(t, first)["isbn"]; got != "" {
		t.Errorf("isbn: got %v, want empty", got)
	}

	second := doMultipart(t, srv, http.MethodPost, "/api/books", fields, nil, token)
	if second.Code != http.StatusCreated {
		t.Fatalf("second book without isbn: %d %s", second.Code, second.Body.String())
	}
}

func TestBookDuplicateISBN(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	first := doMultipart(t, srv, http.MethodPost, "/api/books", validBookFields(t, srv, token), nil, token)
	if first.Code != http.StatusCreated {
		t.Fatalf("first create: %d %s", first.Code, first.Body.String())
	}
	second := doMultipart(t, srv, http.MethodPost, "/api/books", validBookFields(t, srv, token), nil, token)
	if second.Code != http.StatusUnprocessableEntity || !hasError(t, second, "isbn") {
		t.Errorf("expected isbn error, got %d %s", second.Code, second.Body.String())
	}
}

func TestListBooksFilters(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	bySearch := doGet(t, srv, "/api/books", map[string]string{"search": "Laskar"}, token)
	if data, _ := decodeJSON(t, bySearch)["data"].([]any); len(data) != 1 {
		t.Errorf("search Laskar found %d, want 1", len(data))
	}

	catID := firstCategoryID(t, srv, token)
	byCategory := doGet(t, srv, "/api/books", map[string]string{"category_id": catID, "per_page": "100"}, token)
	body := decodeJSON(t, byCategory)
	data, _ := body["data"].([]any)
	for _, item := range data {
		book := item.(map[string]any)
		if book["category"].(map[string]any)["id"].(float64) != mustFloat(catID) {
			t.Errorf("book %v in wrong category", book["id"])
		}
	}

	empty := doGet(t, srv, "/api/books", map[string]string{"search": "zzzznothing"}, token)
	if meta, _ := decodeJSON(t, empty)["meta"].(map[string]any); meta["total"].(float64) != 0 {
		t.Errorf("expected zero results, got %v", meta["total"])
	}
}

func mustFloat(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
