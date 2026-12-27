package domain

import (
	"errors"
	"fmt"
)

var (
	// ErrZoneNotFound indicates no Cloudflare zone accessible by the token
	// matches the hostname.
	ErrZoneNotFound = errors.New("zone cloudflare tidak ditemukan")
	// ErrNotConfigured indicates Cloudflare/Fly credentials are incomplete.
	ErrNotConfigured = errors.New("integrasi domain belum dikonfigurasi")
	// ErrCertNotFound indicates Fly has no certificate entry for a hostname.
	ErrCertNotFound = errors.New("sertifikat fly tidak ditemukan")
)

// HTTPError is returned for non-2xx responses from Cloudflare or Fly.
type HTTPError struct {
	Status  int
	Message string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.Status, e.Message)
}

// UpstreamError wraps a provider failure so handlers can map it to a 502.
type UpstreamError struct {
	Provider string
	Err      error
}

func (e *UpstreamError) Error() string {
	return e.Provider + ": " + e.Err.Error()
}

func (e *UpstreamError) Unwrap() error { return e.Err }

func isHTTPNotFound(err error) bool {
	var he *HTTPError
	return errors.As(err, &he) && he.Status == 404
}
