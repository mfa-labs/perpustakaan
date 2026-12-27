package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"

	"perpus/internal/httpx"
)

var settingKeyRe = regexp.MustCompile(`^[a-z0-9_]+$`)

// GetSettings returns every setting as a key/value map.
func (h *Handler) GetSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.store(r).Settings(r.Context())
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, settings)
}

// UpdateSettings upserts settings from a JSON object. Scalar values are stored
// verbatim; the "faq_items" array is stored as a JSON string under
// "faq_content", matching the original storage format.
func (h *Handler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Format permintaan tidak valid.")
		return
	}

	values := map[string]string{}
	for key, raw := range payload {
		if key == "faq_items" {
			encoded, err := json.Marshal(raw)
			if err != nil {
				httpx.Error(w, http.StatusBadRequest, "Format FAQ tidak valid.")
				return
			}
			values["faq_content"] = string(encoded)
			continue
		}
		if !settingKeyRe.MatchString(key) {
			httpx.Error(w, http.StatusBadRequest, "Nama pengaturan tidak valid: "+key)
			return
		}
		switch typed := raw.(type) {
		case string:
			values[key] = typed
		case float64:
			values[key] = strconv.FormatFloat(typed, 'f', -1, 64)
		case bool:
			values[key] = strconv.FormatBool(typed)
		case nil:
			// Ignore nulls rather than blanking a setting.
		default:
			httpx.Error(w, http.StatusBadRequest, "Nilai pengaturan tidak valid: "+key)
			return
		}
	}

	if err := h.store(r).SetSettings(r.Context(), values); err != nil {
		h.internalError(w)
		return
	}
	settings, err := h.store(r).Settings(r.Context())
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":  "Pengaturan berhasil disimpan.",
		"settings": settings,
	})
}
