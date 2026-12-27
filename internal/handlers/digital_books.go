package handlers

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
)

const (
	maxEbookBytes       = 50 << 20
	maxEbookFormMemory  = 8 << 20
	defaultEbookDirName = "Umum"
)

// ebookUpload is the outcome of handling the "file" multipart field.
type ebookUpload struct {
	FileName string
	Path     string
	MimeType string
	Size     int64
	Provided bool
	Problem  string
}

// ListDigitalBooks returns a paginated, searchable list of digital books.
func (h *Handler) ListDigitalBooks(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 12, 100)
	filter := store.DigitalBookFilter{
		Search:    httpx.Query(r, "search"),
		Directory: httpx.Query(r, "directory"),
		Limit:     perPage,
		Offset:    offset,
	}
	books, total, err := h.store(r).ListDigitalBooks(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if books == nil {
		books = []models.DigitalBook{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: books, Meta: httpx.NewMeta(page, perPage, total)})
}

// ListDigitalBookDirectories returns each directory along with its book count.
func (h *Handler) ListDigitalBookDirectories(w http.ResponseWriter, r *http.Request) {
	dirs, err := h.store(r).DigitalBookDirectories(r.Context())
	if err != nil {
		h.internalError(w)
		return
	}
	if dirs == nil {
		dirs = []models.DigitalBookDirectory{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": dirs})
}

// GetDigitalBook returns a single digital book.
func (h *Handler) GetDigitalBook(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Buku digital tidak ditemukan.")
		return
	}
	book, err := h.store(r).DigitalBookByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Buku digital tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, book)
}

// CreateDigitalBook uploads a new digital book file with its metadata.
func (h *Handler) CreateDigitalBook(w http.ResponseWriter, r *http.Request) {
	params, upload, v, ok := h.ebookParams(w, r, true)
	if !ok {
		return
	}
	if !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	if user, ok := h.currentUser(r); ok {
		id := user.ID
		params.UploadedBy = &id
	}
	params.FileName = upload.FileName
	params.FilePath = upload.Path
	params.FileSize = upload.Size
	params.MimeType = upload.MimeType

	book, err := h.store(r).CreateDigitalBook(r.Context(), params)
	if err != nil {
		h.removeEbook(r, upload.Path)
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusCreated, book)
}

// UpdateDigitalBook edits a digital book, replacing its file when uploaded.
func (h *Handler) UpdateDigitalBook(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Buku digital tidak ditemukan.")
		return
	}
	existing, err := h.store(r).DigitalBookByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Buku digital tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}

	params, upload, v, ok := h.ebookParams(w, r, false)
	if !ok {
		return
	}
	if !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	if upload.Provided {
		params.FileName = upload.FileName
		params.FilePath = upload.Path
		params.FileSize = upload.Size
		params.MimeType = upload.MimeType
	}

	book, err := h.store(r).UpdateDigitalBook(r.Context(), id, params)
	if err != nil {
		if upload.Provided {
			h.removeEbook(r, upload.Path)
		}
		h.internalError(w)
		return
	}
	if upload.Provided || params.URL != "" {
		h.removeEbook(r, existing.FilePath)
	}
	httpx.JSON(w, http.StatusOK, book)
}

// DeleteDigitalBook removes a digital book and its stored file.
func (h *Handler) DeleteDigitalBook(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Buku digital tidak ditemukan.")
		return
	}
	existing, err := h.store(r).DigitalBookByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Buku digital tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	if err := h.store(r).DeleteDigitalBook(r.Context(), id); err != nil {
		h.internalError(w)
		return
	}
	h.removeEbook(r, existing.FilePath)
	httpx.JSON(w, http.StatusOK, httpx.Message{Message: "Buku digital berhasil dihapus."})
}

// ServeDigitalBookFile streams the stored file to an authenticated user.
func (h *Handler) ServeDigitalBookFile(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Buku digital tidak ditemukan.")
		return
	}
	book, err := h.store(r).DigitalBookByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Buku digital tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}

	if book.FilePath == "" {
		httpx.Error(w, http.StatusNotFound, "Berkas tidak ditemukan.")
		return
	}
	rel := filepath.Clean(book.FilePath)
	if filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		httpx.Error(w, http.StatusNotFound, "Berkas tidak ditemukan.")
		return
	}
	file, err := os.Open(filepath.Join(h.uploadDir(r), rel))
	if err != nil {
		if os.IsNotExist(err) {
			httpx.Error(w, http.StatusNotFound, "Berkas tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		h.internalError(w)
		return
	}

	contentType := book.MimeType
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	// E-books are read-only: always inline, never as an attachment download.
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", "inline")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", info.ModTime(), file)
}

// ebookParams parses and validates the multipart digital book form. Metadata is
// validated before the file is written so a rejected request leaves no orphan.
func (h *Handler) ebookParams(w http.ResponseWriter, r *http.Request, requireFile bool) (store.DigitalBookParams, ebookUpload, *httpx.Validator, bool) {
	if err := r.ParseMultipartForm(maxEbookFormMemory); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Format permintaan tidak valid.")
		return store.DigitalBookParams{}, ebookUpload{}, nil, false
	}
	form := httpx.FormValues(r.PostForm)

	title := strings.TrimSpace(form.Get("title"))
	author := strings.TrimSpace(form.Get("author"))
	directory := strings.TrimSpace(form.Get("directory"))
	description := strings.TrimSpace(form.Get("description"))
	link := strings.TrimSpace(form.Get("url"))
	if directory == "" {
		directory = defaultEbookDirName
	}

	v := httpx.NewValidator()
	v.Required("title", title)
	v.MaxLen("title", title, 255)
	v.Required("author", author)
	v.MaxLen("author", author, 255)
	v.MaxLen("directory", directory, 255)
	v.MaxLen("description", description, 2000)
	v.MaxLen("url", link, 2048)
	if link != "" && !validEbookURL(link) {
		v.Add("url", "Tautan harus berupa URL http:// atau https:// yang valid.")
	}

	hasFile := len(r.MultipartForm.File["file"]) > 0
	if requireFile && link == "" && !hasFile {
		v.Add("file", "Unggah berkas atau isi tautan URL.")
	}
	if !v.OK() {
		return store.DigitalBookParams{}, ebookUpload{}, v, true
	}

	params := store.DigitalBookParams{
		Title:       title,
		Author:      author,
		Directory:   directory,
		Description: strPtr(description),
		URL:         link,
	}
	if link != "" {
		return params, ebookUpload{}, v, true
	}

	upload, err := h.readEbook(r)
	if err != nil {
		h.internalError(w)
		return store.DigitalBookParams{}, ebookUpload{}, nil, false
	}
	if upload.Problem != "" {
		v.Add("file", upload.Problem)
	}
	if requireFile && !upload.Provided && upload.Problem == "" {
		v.Add("file", "Unggah berkas atau isi tautan URL.")
	}

	return params, upload, v, true
}

// validEbookURL reports whether value is an absolute http(s) URL.
func validEbookURL(value string) bool {
	if strings.ContainsAny(value, " \t\r\n") {
		return false
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

// readEbook validates and stores the uploaded PDF/EPUB file.
func (h *Handler) readEbook(r *http.Request) (ebookUpload, error) {
	file, header, err := r.FormFile("file")
	if err != nil {
		if err == http.ErrMissingFile {
			return ebookUpload{}, nil
		}
		return ebookUpload{}, err
	}
	defer file.Close()

	if header.Size > maxEbookBytes {
		return ebookUpload{Provided: true, Problem: "Ukuran berkas maksimal 50 MB."}, nil
	}

	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return ebookUpload{}, err
	}
	head = head[:n]

	ext := strings.ToLower(filepath.Ext(header.Filename))
	var contentType string
	switch ext {
	case ".pdf":
		if !bytes.HasPrefix(head, []byte("%PDF-")) {
			return ebookUpload{Provided: true, Problem: "Berkas harus berupa PDF atau EPUB yang valid."}, nil
		}
		contentType = "application/pdf"
	case ".epub":
		if !bytes.HasPrefix(head, []byte("PK\x03\x04")) {
			return ebookUpload{Provided: true, Problem: "Berkas harus berupa PDF atau EPUB yang valid."}, nil
		}
		contentType = "application/epub+zip"
	default:
		return ebookUpload{Provided: true, Problem: "Berkas harus berupa PDF atau EPUB."}, nil
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return ebookUpload{}, err
	}

	name, err := randomName(header.Filename)
	if err != nil {
		return ebookUpload{}, err
	}
	if err := os.MkdirAll(h.ebookDir(r), 0o755); err != nil {
		return ebookUpload{}, err
	}
	destination := filepath.Join(h.ebookDir(r), name)
	out, err := os.Create(destination)
	if err != nil {
		return ebookUpload{}, err
	}
	defer out.Close()

	size, err := io.Copy(out, file)
	if err != nil {
		_ = os.Remove(destination)
		return ebookUpload{}, err
	}
	return ebookUpload{
		FileName: displayFileName(header.Filename, ext),
		Path:     "ebooks/" + name,
		MimeType: contentType,
		Size:     size,
		Provided: true,
	}, nil
}

// displayFileName strips any path components from an uploaded filename.
func displayFileName(original, ext string) string {
	base := filepath.Base(strings.ReplaceAll(original, "\\", "/"))
	if base == "" || base == "." || base == string(filepath.Separator) {
		return "buku-digital" + ext
	}
	return base
}

// removeEbook deletes a stored file, ignoring missing files.
func (h *Handler) removeEbook(r *http.Request, relPath string) {
	if relPath == "" {
		return
	}
	_ = os.Remove(filepath.Join(h.uploadDir(r), relPath))
}
