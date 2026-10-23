// Package store is the data-access layer. It speaks SQL against SQLite and
// returns domain models; it holds no HTTP or business-rule logic.
package store

import (
	"database/sql"
	"strings"
)

// Store provides access to the database.
type Store struct {
	db *sql.DB
}

// New returns a Store backed by db.
func New(db *sql.DB) *Store { return &Store{db: db} }

// DB exposes the underlying connection for health checks and tests.
func (s *Store) DB() *sql.DB { return s.db }

// nullString converts a nullable column into a *string.
func nullString(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	return &v.String
}

// nullInt64 converts a nullable column into a *int64.
func nullInt64(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	return &v.Int64
}

// derefString returns the string value of a nullable column, or "".
func derefString(v sql.NullString) string {
	if !v.Valid {
		return ""
	}
	return v.String
}

// valOrNil returns nil for an empty string so it stores as SQL NULL.
func valOrNil(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

// ptrOrNil returns nil when p is nil, else the pointed-to value.
func ptrOrNil(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}
