package handlers

import (
	"net/http"
	"strings"

	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
)

// ListGuestBooks returns a paginated list of guest book entries.
func (h *Handler) ListGuestBooks(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 10, 200)
	filter := store.GuestBookFilter{
		Search:    httpx.Query(r, "search"),
		VisitType: httpx.Query(r, "type"),
		Limit:     perPage,
		Offset:    offset,
	}
	if raw := httpx.Query(r, "approved"); raw != "" {
		approved := raw == "1" || raw == "true"
		filter.Approved = &approved
	}

	entries, total, err := h.store(r).ListGuestBooks(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if entries == nil {
		entries = []models.GuestBook{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: entries, Meta: httpx.NewMeta(page, perPage, total)})
}

type guestBookRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

// CreateGuestBook accepts a public contact form submission.
func (h *Handler) CreateGuestBook(w http.ResponseWriter, r *http.Request) {
	var req guestBookRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.Subject = strings.TrimSpace(req.Subject)
	req.Message = strings.TrimSpace(req.Message)

	validator := httpx.NewValidator()
	validator.Required("name", req.Name)
	validator.MaxLen("name", req.Name, 255)
	validator.Required("email", req.Email)
	validator.Email("email", req.Email)
	validator.MaxLen("email", req.Email, 255)
	validator.Required("subject", req.Subject)
	validator.MaxLen("subject", req.Subject, 255)
	validator.Required("message", req.Message)
	validator.MaxLen("message", req.Message, 1000)
	if !validator.OK() {
		httpx.Validation(w, validator.Errors())
		return
	}

	entry, err := h.store(r).CreateGuestBook(r.Context(), store.GuestBookParams{
		Name:      req.Name,
		VisitType: models.GuestTypeSaran,
		Message:   "[" + req.Subject + "] " + req.Message,
	})
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusCreated, entry)
}

// ApproveGuestBook marks an entry as approved.
func (h *Handler) ApproveGuestBook(w http.ResponseWriter, r *http.Request) {
	h.setGuestBookApproval(w, r, true)
}

// RejectGuestBook marks an entry as not approved.
func (h *Handler) RejectGuestBook(w http.ResponseWriter, r *http.Request) {
	h.setGuestBookApproval(w, r, false)
}

func (h *Handler) setGuestBookApproval(w http.ResponseWriter, r *http.Request, approved bool) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Data tidak ditemukan.")
		return
	}
	if _, err := h.store(r).GuestBookByID(r.Context(), id); err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Data tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	entry, err := h.store(r).SetGuestBookApproval(r.Context(), id, approved)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, entry)
}
