package httpx

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// Validator accumulates per-field validation errors using Indonesian messages,
// matching the original application's wording.
type Validator struct {
	errs map[string][]string
}

// NewValidator returns an empty validator.
func NewValidator() *Validator {
	return &Validator{errs: map[string][]string{}}
}

// Add records a message for a field.
func (v *Validator) Add(field, message string) {
	v.errs[field] = append(v.errs[field], message)
}

// Errors returns the accumulated errors (never nil when invalid).
func (v *Validator) Errors() map[string][]string { return v.errs }

// OK reports whether no errors were recorded.
func (v *Validator) OK() bool { return len(v.errs) == 0 }

// Required records an error when value is empty.
func (v *Validator) Required(field, value string) {
	if strings.TrimSpace(value) == "" {
		v.Add(field, "Kolom "+field+" wajib diisi.")
	}
}

// MaxLen records an error when value is longer than n characters.
func (v *Validator) MaxLen(field, value string, n int) {
	if len([]rune(value)) > n {
		v.Add(field, fmt.Sprintf("Kolom %s maksimal %d karakter.", field, n))
	}
}

// MinLen records an error when value is shorter than n characters (and non-empty).
func (v *Validator) MinLen(field, value string, n int) {
	if value != "" && len([]rune(value)) < n {
		v.Add(field, fmt.Sprintf("Kolom %s minimal %d karakter.", field, n))
	}
}

// Email records an error when value is not empty and not a valid email.
func (v *Validator) Email(field, value string) {
	if value == "" {
		return
	}
	if !emailRe.MatchString(value) {
		v.Add(field, "Kolom "+field+" harus berupa alamat email yang valid.")
	}
}

// Int records an error when value is not an integer.
func (v *Validator) Int(field, value string) {
	if value == "" {
		return
	}
	if !intRe.MatchString(value) {
		v.Add(field, "Kolom "+field+" harus berupa angka bulat.")
	}
}

// In records an error when value is non-empty and not one of allowed.
func (v *Validator) In(field, value string, allowed ...string) {
	if value == "" {
		return
	}
	for _, a := range allowed {
		if value == a {
			return
		}
	}
	v.Add(field, "Kolom "+field+" yang dipilih tidak valid.")
}

// Match records an error when the two values differ.
func (v *Validator) Match(field, value, other, otherField string) {
	if value != other {
		v.Add(field, fmt.Sprintf("Konfirmasi %s tidak cocok.", otherField))
	}
}

var (
	emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	intRe   = regexp.MustCompile(`^-?\d+$`)
)

// LooksLikeEmail reports whether s is a syntactically valid email address. It
// mirrors PHP's FILTER_VALIDATE_EMAIL closely enough to distinguish email from
// NISN logins.
func LooksLikeEmail(s string) bool { return emailRe.MatchString(strings.TrimSpace(s)) }

// FormValues converts url.Values into a flat accessor used by handlers dealing
// with multipart form uploads.
type FormValues url.Values

// Get returns a trimmed value.
func (f FormValues) Get(key string) string {
	if f == nil {
		return ""
	}
	return strings.TrimSpace(url.Values(f).Get(key))
}

// Has reports whether the key was present at all.
func (f FormValues) Has(key string) bool {
	if f == nil {
		return false
	}
	_, ok := url.Values(f)[key]
	return ok
}
