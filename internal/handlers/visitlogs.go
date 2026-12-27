package handlers

import (
	"net/http"
	"strings"

	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
)

// ListVisitLogs returns a paginated list of physical visits.
func (h *Handler) ListVisitLogs(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 15, 200)
	logs, total, err := h.store(r).ListVisitLogs(r.Context(), store.VisitLogFilter{
		Search: httpx.Query(r, "search"),
		Limit:  perPage,
		Offset: offset,
	})
	if err != nil {
		h.internalError(w)
		return
	}
	if logs == nil {
		logs = []models.VisitLog{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: logs, Meta: httpx.NewMeta(page, perPage, total)})
}

type visitLogRequest struct {
	Tab            string `json:"tab"`
	NISN           string `json:"nisn"`
	Name           string `json:"name"`
	Institution    string `json:"institution"`
	IdentityNumber string `json:"identity_number"`
	Keterangan     string `json:"keterangan"`
}

// CheckIn records a library visit (public kiosk endpoint).
func (h *Handler) CheckIn(w http.ResponseWriter, r *http.Request) {
	var req visitLogRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	tab := strings.ToLower(strings.TrimSpace(req.Tab))
	if tab == "" {
		tab = "siswa"
	}
	req.NISN = strings.TrimSpace(req.NISN)
	req.Name = strings.TrimSpace(req.Name)
	req.Institution = strings.TrimSpace(req.Institution)
	req.Keterangan = strings.TrimSpace(req.Keterangan)

	validator := httpx.NewValidator()
	params := store.VisitLogParams{
		Institution: strPtr(req.Institution),
		Keterangan:  strPtr(req.Keterangan),
	}

	if tab == "umum" {
		validator.Required("name", req.Name)
		validator.MaxLen("name", req.Name, 255)
		params.Name = req.Name
	} else {
		validator.Required("nisn", req.NISN)
		validator.MaxLen("nisn", req.NISN, 255)
		if req.NISN != "" {
			user, err := h.store(r).UserByNISN(r.Context(), req.NISN)
			if err != nil && !isNotFound(err) {
				h.internalError(w)
				return
			}
			if user != nil {
				params.Name = user.Name
			} else {
				params.Name = "Siswa NISN " + req.NISN
			}
			params.NISN = &req.NISN
		}
	}
	if !validator.OK() {
		httpx.Validation(w, validator.Errors())
		return
	}

	visit, err := h.store(r).CheckIn(r.Context(), params)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusCreated, visit)
}

// CheckOut records a visitor's departure.
func (h *Handler) CheckOut(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Data kunjungan tidak ditemukan.")
		return
	}
	if _, err := h.store(r).VisitLogByID(r.Context(), id); err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Data kunjungan tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	visit, err := h.store(r).CheckOut(r.Context(), id)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, visit)
}
