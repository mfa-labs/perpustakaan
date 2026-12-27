package handlers

import (
	"net/http"
	"strings"

	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
)

func toCategoryParams(req categoryRequest) store.CreateCategoryParams {
	return store.CreateCategoryParams{
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
	}
}

type categoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (req *categoryRequest) validate() *httpx.Validator {
	v := httpx.NewValidator()
	v.Required("name", req.Name)
	v.MaxLen("name", req.Name, 255)
	v.MaxLen("description", req.Description, 500)
	return v
}

// ListCategories returns a paginated list of categories with book counts.
func (h *Handler) ListCategories(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 10, 500)
	categories, total, err := h.store(r).ListCategories(r.Context(), httpx.Query(r, "search"), perPage, offset)
	if err != nil {
		h.internalError(w)
		return
	}
	if categories == nil {
		categories = []models.Category{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: categories, Meta: httpx.NewMeta(page, perPage, total)})
}

// CreateCategory adds a category.
func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req categoryRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	if v := req.validate(); !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	category, err := h.store(r).CreateCategory(r.Context(), toCategoryParams(req))
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusCreated, category)
}

// UpdateCategory edits a category.
func (h *Handler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Data tidak ditemukan.")
		return
	}
	if _, err := h.store(r).CategoryByID(r.Context(), id); err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Data tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}

	var req categoryRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	if v := req.validate(); !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	category, err := h.store(r).UpdateCategory(r.Context(), id, toCategoryParams(req))
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, category)
}

// DeleteCategory removes a category and its books.
func (h *Handler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Data tidak ditemukan.")
		return
	}
	if _, err := h.store(r).CategoryByID(r.Context(), id); err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Data tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	if err := h.store(r).DeleteCategory(r.Context(), id); err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.Message{Message: "Kategori berhasil dihapus."})
}
