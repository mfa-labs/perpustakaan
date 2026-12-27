// Package handlers implements the HTTP API endpoints.
package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"perpus/internal/auth"
	"perpus/internal/config"
	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
	"perpus/internal/tenant"
)

// Handler holds the dependencies shared by API handlers.
type Handler struct {
	cfg config.Config
}

// New returns a Handler.
func New(cfg config.Config) *Handler {
	return &Handler{cfg: cfg}
}

// store returns the tenant-scoped store attached to the request context.
func (h *Handler) store(r *http.Request) *store.Store {
	return tenant.MustRuntime(r.Context()).Store
}

// uploadDir returns the tenant's uploads root directory.
func (h *Handler) uploadDir(r *http.Request) string {
	return tenant.MustRuntime(r.Context()).UploadDir
}

// coverDir returns the tenant's book cover directory.
func (h *Handler) coverDir(r *http.Request) string {
	return filepath.Join(h.uploadDir(r), "covers")
}

// ebookDir returns the tenant's digital book directory.
func (h *Handler) ebookDir(r *http.Request) string {
	return filepath.Join(h.uploadDir(r), "ebooks")
}

// currentUser returns the authenticated user for a request.
func (h *Handler) currentUser(r *http.Request) (*models.User, bool) {
	return auth.User(r.Context())
}

// decodeJSON reads a JSON body, responding with 400 on malformed input.
func (h *Handler) decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := httpx.Decode(r, dst); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Format permintaan tidak valid.")
		return false
	}
	return true
}

// internalError is the standard 500 response.
func (h *Handler) internalError(w http.ResponseWriter) {
	httpx.Error(w, http.StatusInternalServerError, "Terjadi kesalahan pada server.")
}

// isNotFound reports whether err is a missing-row error.
func isNotFound(err error) bool { return errors.Is(err, sql.ErrNoRows) }

// normalizeRole trims and lowercases a role value.
func normalizeRole(role string) string { return strings.ToLower(strings.TrimSpace(role)) }

// strPtr converts an optional, possibly-blank value into a *string.
func strPtr(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
