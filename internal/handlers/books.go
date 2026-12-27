package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
)

// ListBooks returns a paginated, searchable catalogue.
func (h *Handler) ListBooks(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 10, 500)
	filter := store.BookFilter{
		Search:        httpx.Query(r, "search"),
		CategoryID:    int64(httpx.QueryInt(r, "category_id", 0)),
		OnlyInStock:   httpx.QueryBool(r, "in_stock"),
		AvailableOnly: httpx.QueryBool(r, "available"),
		Limit:         perPage,
		Offset:        offset,
	}
	books, total, err := h.store(r).ListBooks(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if books == nil {
		books = []models.Book{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: books, Meta: httpx.NewMeta(page, perPage, total)})
}

// GetBook returns a single book.
func (h *Handler) GetBook(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Buku tidak ditemukan.")
		return
	}
	book, err := h.store(r).BookByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Buku tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, book)
}

// CreateBook adds a book, accepting a multipart form with an optional cover.
func (h *Handler) CreateBook(w http.ResponseWriter, r *http.Request) {
	params, cover, v, ok := h.bookParams(w, r, 0)
	if !ok {
		return
	}
	if !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	if cover.Provided && cover.Problem == "" {
		params.CoverImage = &cover.Path
	}

	book, err := h.store(r).CreateBook(r.Context(), params)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusCreated, book)
}

// UpdateBook edits a book, replacing its cover when a new one is uploaded.
func (h *Handler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Buku tidak ditemukan.")
		return
	}
	existing, err := h.store(r).BookByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Buku tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}

	params, cover, v, ok := h.bookParams(w, r, id)
	if !ok {
		return
	}
	if !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	if cover.Provided && cover.Problem == "" {
		params.CoverImage = &cover.Path
	}

	book, err := h.store(r).UpdateBook(r.Context(), id, params)
	if err != nil {
		h.internalError(w)
		return
	}
	if params.CoverImage != nil && existing.CoverImage != nil {
		h.removeCover(r, *existing.CoverImage)
	}
	httpx.JSON(w, http.StatusOK, book)
}

// DeleteBook removes a book and its cover.
func (h *Handler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Buku tidak ditemukan.")
		return
	}
	existing, err := h.store(r).BookByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Buku tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	if err := h.store(r).DeleteBook(r.Context(), id); err != nil {
		h.internalError(w)
		return
	}
	if existing.CoverImage != nil {
		h.removeCover(r, *existing.CoverImage)
	}
	httpx.JSON(w, http.StatusOK, httpx.Message{Message: "Buku berhasil dihapus."})
}

// bookParams parses and validates the book form, mirroring the original rules.
func (h *Handler) bookParams(w http.ResponseWriter, r *http.Request, excludeID int64) (store.BookParams, coverUpload, *httpx.Validator, bool) {
	if err := r.ParseMultipartForm(maxCoverBytes); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Format permintaan tidak valid.")
		return store.BookParams{}, coverUpload{}, nil, false
	}
	form := httpx.FormValues(r.PostForm)

	title := form.Get("title")
	author := form.Get("author")
	publisher := form.Get("publisher")
	year := form.Get("year")
	isbn := form.Get("isbn")
	edition := form.Get("edition")
	language := form.Get("language")
	pageCount := form.Get("page_count")
	synopsis := form.Get("synopsis")
	stock := form.Get("stock")
	categoryID := form.Get("categoryId")

	v := httpx.NewValidator()
	v.Required("title", title)
	v.MaxLen("title", title, 255)
	v.Required("author", author)
	v.MaxLen("author", author, 255)
	v.Required("publisher", publisher)
	v.MaxLen("publisher", publisher, 255)
	v.MaxLen("isbn", isbn, 255)
	v.MaxLen("edition", edition, 255)
	v.Required("language", language)
	v.MaxLen("language", language, 255)

	yearValue := parseYear(year, v)
	stockValue := parseStock(stock, v)
	pageValue, okPage := parsePageCount(pageCount, v)
	catValue, okCat := parseCategoryID(categoryID, v)

	if isbn != "" {
		if exists, err := h.store(r).ISBNExists(r.Context(), isbn, excludeID); err != nil {
			h.internalError(w)
			return store.BookParams{}, coverUpload{}, nil, false
		} else if exists {
			v.Add("isbn", "ISBN sudah terdaftar.")
		}
	}
	if okCat {
		if exists, err := h.store(r).CategoryExists(r.Context(), catValue); err != nil {
			h.internalError(w)
			return store.BookParams{}, coverUpload{}, nil, false
		} else if !exists {
			v.Add("categoryId", "Kategori yang dipilih tidak valid.")
		}
	}

	cover, err := h.readCover(r)
	if err != nil {
		h.internalError(w)
		return store.BookParams{}, coverUpload{}, nil, false
	}
	if cover.Problem != "" {
		v.Add("coverImage", cover.Problem)
	}

	params := store.BookParams{
		CategoryID: catValue,
		Title:      title,
		Author:     author,
		Publisher:  publisher,
		Year:       yearValue,
		ISBN:       isbn,
		Edition:    strPtr(edition),
		Language:   language,
		Synopsis:   strPtr(synopsis),
		Stock:      stockValue,
	}
	if okPage && pageCount != "" {
		params.PageCount = &pageValue
	}
	return params, cover, v, true
}

func parseYear(value string, v *httpx.Validator) int {
	if value == "" {
		v.Add("year", "Kolom year wajib diisi.")
		return 0
	}
	n, err := strconv.Atoi(value)
	if err != nil || len(strings.TrimSpace(value)) != 4 {
		v.Add("year", "Kolom year harus berupa 4 digit tahun.")
		return 0
	}
	if n < 1900 || n > 2030 {
		v.Add("year", "Kolom year harus antara 1900 dan 2030.")
		return 0
	}
	return n
}

func parseStock(value string, v *httpx.Validator) int {
	if value == "" {
		v.Add("stock", "Kolom stock wajib diisi.")
		return 0
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		v.Add("stock", "Kolom stock harus berupa angka bulat.")
		return 0
	}
	if n < 0 {
		v.Add("stock", "Kolom stock minimal 0.")
		return 0
	}
	return n
}

func parsePageCount(value string, v *httpx.Validator) (int, bool) {
	if value == "" {
		return 0, true
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		v.Add("page_count", "Kolom page count harus berupa angka bulat.")
		return 0, false
	}
	if n < 1 {
		v.Add("page_count", "Kolom page count minimal 1.")
		return 0, false
	}
	return n, true
}

func parseCategoryID(value string, v *httpx.Validator) (int64, bool) {
	if value == "" {
		v.Add("categoryId", "Kolom categoryId wajib diisi.")
		return 0, false
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n <= 0 {
		v.Add("categoryId", "Kategori yang dipilih tidak valid.")
		return 0, false
	}
	return n, true
}
