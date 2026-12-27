package handlers

import (
	"net/http"
	"strings"

	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
)

var literaryCategories = []string{
	models.WorkCerpen, models.WorkPuisi, models.WorkEsai,
	models.WorkReviewBuku, models.WorkArtikel, models.WorkLainnya,
}

type literaryRequest struct {
	Title       string `json:"title"`
	AuthorName  string `json:"author_name"`
	AuthorClass string `json:"author_class"`
	Category    string `json:"category"`
	Content     string `json:"content"`
	Excerpt     string `json:"excerpt"`
	IsApproved  bool   `json:"is_approved"`
	IsFeatured  bool   `json:"is_featured"`
}

func (req *literaryRequest) validate() *httpx.Validator {
	v := httpx.NewValidator()
	v.Required("author_name", req.AuthorName)
	v.MaxLen("author_name", req.AuthorName, 255)
	v.MaxLen("author_class", req.AuthorClass, 255)
	v.Required("title", req.Title)
	v.MaxLen("title", req.Title, 255)
	v.Required("category", req.Category)
	v.In("category", req.Category, literaryCategories...)
	v.Required("content", req.Content)
	v.MaxLen("excerpt", req.Excerpt, 500)
	return v
}

// stripTags removes HTML tags and collapses whitespace.
func stripTags(value string) string {
	var b strings.Builder
	inTag := false
	for _, r := range value {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// autoExcerpt builds a 150-character excerpt from the content.
func autoExcerpt(content string) string {
	runes := []rune(stripTags(content))
	if len(runes) <= 150 {
		return string(runes)
	}
	return strings.TrimSpace(string(runes[:150]))
}

// ListLiteraryWorks returns a paginated list of literary works.
func (h *Handler) ListLiteraryWorks(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 10, 200)
	filter := store.LiteraryFilter{
		Search:   httpx.Query(r, "search"),
		Category: httpx.Query(r, "category"),
		Limit:    perPage,
		Offset:   offset,
	}
	switch httpx.Query(r, "status") {
	case "approved":
		approved := true
		filter.Approved = &approved
	case "pending":
		approved := false
		filter.Approved = &approved
	}

	works, total, err := h.store(r).ListLiterary(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if works == nil {
		works = []models.LiteraryWork{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: works, Meta: httpx.NewMeta(page, perPage, total)})
}

// GetLiteraryWork returns one work.
func (h *Handler) GetLiteraryWork(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
		return
	}
	work, err := h.store(r).LiteraryByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, work)
}

// CreateLiteraryWork adds a work from the admin area.
func (h *Handler) CreateLiteraryWork(w http.ResponseWriter, r *http.Request) {
	var req literaryRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	if v := req.validate(); !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	work, err := h.store(r).CreateLiterary(r.Context(), store.LiteraryParams{
		Title:       strings.TrimSpace(req.Title),
		AuthorName:  strings.TrimSpace(req.AuthorName),
		AuthorClass: strPtr(req.AuthorClass),
		Category:    req.Category,
		Content:     req.Content,
		Excerpt:     strPtr(excerptOr(req.Excerpt, req.Content)),
		IsApproved:  req.IsApproved,
		IsFeatured:  req.IsFeatured,
	})
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusCreated, work)
}

// UpdateLiteraryWork edits a work.
func (h *Handler) UpdateLiteraryWork(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
		return
	}
	if _, err := h.store(r).LiteraryByID(r.Context(), id); err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}

	var req literaryRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	if v := req.validate(); !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	work, err := h.store(r).UpdateLiterary(r.Context(), id, store.LiteraryParams{
		Title:       strings.TrimSpace(req.Title),
		AuthorName:  strings.TrimSpace(req.AuthorName),
		AuthorClass: strPtr(req.AuthorClass),
		Category:    req.Category,
		Content:     req.Content,
		Excerpt:     strPtr(excerptOr(req.Excerpt, req.Content)),
		IsApproved:  req.IsApproved,
		IsFeatured:  req.IsFeatured,
	})
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, work)
}

// DeleteLiteraryWork removes a work.
func (h *Handler) DeleteLiteraryWork(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
		return
	}
	if _, err := h.store(r).LiteraryByID(r.Context(), id); err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	if err := h.store(r).DeleteLiterary(r.Context(), id); err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.Message{Message: "Karya berhasil dihapus."})
}

// ApproveLiteraryWork approves a work.
func (h *Handler) ApproveLiteraryWork(w http.ResponseWriter, r *http.Request) {
	h.setLiteraryApproval(w, r, true)
}

// RejectLiteraryWork rejects a work.
func (h *Handler) RejectLiteraryWork(w http.ResponseWriter, r *http.Request) {
	h.setLiteraryApproval(w, r, false)
}

func (h *Handler) setLiteraryApproval(w http.ResponseWriter, r *http.Request, approved bool) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
		return
	}
	if _, err := h.store(r).LiteraryByID(r.Context(), id); err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	work, err := h.store(r).SetLiteraryApproval(r.Context(), id, approved)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, work)
}

// FeatureLiteraryWork toggles the featured flag.
func (h *Handler) FeatureLiteraryWork(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
		return
	}
	existing, err := h.store(r).LiteraryByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	work, err := h.store(r).SetLiteraryFeatured(r.Context(), id, !existing.IsFeatured)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, work)
}

func excerptOr(excerpt, content string) string {
	if strings.TrimSpace(excerpt) != "" {
		return strings.TrimSpace(excerpt)
	}
	return autoExcerpt(content)
}
