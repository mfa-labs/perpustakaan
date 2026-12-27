package handlers

import (
	"net/http"
	"strings"

	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
)

type announcementRequest struct {
	Title       string `json:"title"`
	Content     string `json:"content"`
	IsPublished bool   `json:"is_published"`
}

func (req *announcementRequest) validate() *httpx.Validator {
	v := httpx.NewValidator()
	v.Required("title", req.Title)
	v.MaxLen("title", req.Title, 255)
	v.Required("content", req.Content)
	return v
}

// ListAnnouncements returns a paginated list of announcements.
func (h *Handler) ListAnnouncements(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 10, 200)
	filter := store.AnnouncementFilter{
		Search: httpx.Query(r, "search"),
		Limit:  perPage,
		Offset: offset,
	}
	switch httpx.Query(r, "status") {
	case "published":
		published := true
		filter.Published = &published
	case "draft":
		published := false
		filter.Published = &published
	}

	items, total, err := h.store(r).ListAnnouncements(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if items == nil {
		items = []models.Announcement{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: items, Meta: httpx.NewMeta(page, perPage, total)})
}

// GetAnnouncement returns one announcement.
func (h *Handler) GetAnnouncement(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Pengumuman tidak ditemukan.")
		return
	}
	item, err := h.store(r).AnnouncementByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Pengumuman tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

// CreateAnnouncement adds an announcement.
func (h *Handler) CreateAnnouncement(w http.ResponseWriter, r *http.Request) {
	var req announcementRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	if v := req.validate(); !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	item, err := h.store(r).CreateAnnouncement(r.Context(), store.AnnouncementParams{
		Title:       strings.TrimSpace(req.Title),
		Content:     req.Content,
		IsPublished: req.IsPublished,
	})
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusCreated, item)
}

// UpdateAnnouncement edits an announcement.
func (h *Handler) UpdateAnnouncement(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Pengumuman tidak ditemukan.")
		return
	}
	if _, err := h.store(r).AnnouncementByID(r.Context(), id); err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Pengumuman tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}

	var req announcementRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	if v := req.validate(); !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	item, err := h.store(r).UpdateAnnouncement(r.Context(), id, store.AnnouncementParams{
		Title:       strings.TrimSpace(req.Title),
		Content:     req.Content,
		IsPublished: req.IsPublished,
	})
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

// ToggleAnnouncementPublish flips the published flag.
func (h *Handler) ToggleAnnouncementPublish(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Pengumuman tidak ditemukan.")
		return
	}
	if _, err := h.store(r).AnnouncementByID(r.Context(), id); err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Pengumuman tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	item, err := h.store(r).ToggleAnnouncementPublish(r.Context(), id)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

// DeleteAnnouncement removes an announcement.
func (h *Handler) DeleteAnnouncement(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Pengumuman tidak ditemukan.")
		return
	}
	if _, err := h.store(r).AnnouncementByID(r.Context(), id); err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Pengumuman tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	if err := h.store(r).DeleteAnnouncement(r.Context(), id); err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.Message{Message: "Pengumuman berhasil dihapus."})
}
