// Package timeutil centralizes how dates and timestamps are formatted for
// storage in SQLite. Timestamps use RFC3339 in UTC; date-only values use
// YYYY-MM-DD. Both formats sort and compare correctly as text.
package timeutil

import "time"

const (
	// DateLayout is the storage format for date-only columns.
	DateLayout = "2006-01-02"
	// TimeLayout is the storage format for timestamp columns.
	TimeLayout = time.RFC3339
)

// Now returns the current time in UTC.
func Now() time.Time { return time.Now().UTC() }

// NowString returns the current UTC timestamp formatted for storage.
func NowString() string { return Now().Format(TimeLayout) }

// Today returns today's UTC date formatted for storage.
func Today() string { return Now().Format(DateLayout) }

// FormatDate formats a time as a storage date.
func FormatDate(t time.Time) string { return t.Format(DateLayout) }

// FormatTime formats a time as a storage timestamp.
func FormatTime(t time.Time) string { return t.Format(TimeLayout) }

// ParseDate parses a storage date.
func ParseDate(s string) (time.Time, error) { return time.Parse(DateLayout, s) }

// ParseTime parses a storage timestamp, accepting RFC3339.
func ParseTime(s string) (time.Time, error) { return time.Parse(TimeLayout, s) }
