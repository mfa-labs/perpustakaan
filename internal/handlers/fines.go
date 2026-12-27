package handlers

import (
	"net/http"

	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
)

// ListFines returns a paginated list of fines.
func (h *Handler) ListFines(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 15, 200)
	filter := store.FineFilter{
		Search: httpx.Query(r, "search"),
		Limit:  perPage,
		Offset: offset,
	}
	if raw := httpx.Query(r, "paid"); raw != "" {
		paid := raw == "1" || raw == "true"
		filter.Paid = &paid
	}

	fines, total, err := h.store(r).ListFines(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if fines == nil {
		fines = []models.Fine{}
	}
	unpaidTotal, err := h.store(r).SumUnpaidFines(r.Context())
	if err != nil {
		h.internalError(w)
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"data":         fines,
		"meta":         httpx.NewMeta(page, perPage, total),
		"total_unpaid": unpaidTotal,
	})
}

// GetFine returns a single fine.
func (h *Handler) GetFine(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Denda tidak ditemukan.")
		return
	}
	fine, err := h.store(r).FineByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Denda tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, fine)
}

// PayFine marks a fine as settled.
func (h *Handler) PayFine(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Denda tidak ditemukan.")
		return
	}
	existing, err := h.store(r).FineByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Denda tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	if existing.Paid {
		httpx.Validation(w, map[string][]string{"fine": {"Denda ini sudah lunas."}})
		return
	}

	fine, err := h.store(r).PayFine(r.Context(), id)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, fine)
}
