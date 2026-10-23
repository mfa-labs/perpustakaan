// Package httpx contains shared HTTP helpers: JSON encoding, the API error
// envelope, pagination and request decoding.
package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// Meta describes a page of results.
type Meta struct {
	Page     int `json:"page"`
	PerPage  int `json:"per_page"`
	Total    int `json:"total"`
	LastPage int `json:"last_page"`
}

// List wraps a page of results with its pagination metadata.
type List struct {
	Data any  `json:"data"`
	Meta Meta `json:"meta"`
}

// Message is the standard single-message envelope.
type Message struct {
	Message string `json:"message"`
}

// Errors is the validation error envelope (HTTP 422).
type Errors struct {
	Message string              `json:"message"`
	Errors  map[string][]string `json:"errors"`
}

// NewMeta builds pagination metadata, clamping values to sane ranges.
func NewMeta(page, perPage, total int) Meta {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 15
	}
	last := 0
	if perPage > 0 {
		last = (total + perPage - 1) / perPage
	}
	return Meta{Page: page, PerPage: perPage, Total: total, LastPage: last}
}

// JSON writes v as a JSON response with the given status code.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}

// NoContent writes an empty 204 response.
func NoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }

// Error writes the standard error envelope with a single message.
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, Message{Message: message})
}

// Validation writes a 422 response carrying per-field messages.
func Validation(w http.ResponseWriter, errors map[string][]string) {
	JSON(w, http.StatusUnprocessableEntity, Errors{
		Message: "Data yang diberikan tidak valid.",
		Errors:  errors,
	})
}

// Decode reads a JSON request body into dst, rejecting unknown fields and
// trailing content. An empty body is treated as an empty object.
func Decode(r *http.Request, dst any) error {
	if r.Body == nil {
		return nil
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	return nil
}

// Pagination extracts page and per_page from the query string, with a default
// page size and an optional maximum.
func Pagination(r *http.Request, defaultPerPage, maxPerPage int) (page, perPage, offset int) {
	page = QueryInt(r, "page", 1)
	if page < 1 {
		page = 1
	}
	perPage = QueryInt(r, "per_page", defaultPerPage)
	if perPage < 1 {
		perPage = defaultPerPage
	}
	if maxPerPage > 0 && perPage > maxPerPage {
		perPage = maxPerPage
	}
	offset = (page - 1) * perPage
	return page, perPage, offset
}

// Query returns a trimmed query-string value.
func Query(r *http.Request, key string) string {
	return strings.TrimSpace(r.URL.Query().Get(key))
}

// QueryInt returns a query-string integer or the fallback when absent/invalid.
func QueryInt(r *http.Request, key string, fallback int) int {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

// QueryBool returns a query-string boolean, accepting the common truthy forms.
func QueryBool(r *http.Request, key string) bool {
	switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get(key))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// PathInt parses a numeric path parameter, returning ok=false when invalid.
func PathInt(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}
