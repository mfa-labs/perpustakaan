// Package tenant manages the multi-tenant control plane: domain resolution,
// per-tenant runtimes (database + uploads), seed template provisioning, and
// tenant reset/clear operations.
package tenant

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"regexp"
	"strings"

	"perpus/internal/config"
	"perpus/internal/store"
)

var (
	ErrTenantNotFound = errors.New("tenant tidak ditemukan")
	ErrSlugTaken      = errors.New("slug sudah dipakai")
	ErrDomainTaken    = errors.New("domain sudah dipakai")
	ErrDomainNotFound = errors.New("domain tidak ditemukan")
	ErrReservedDomain = errors.New("domain dipakai platform")
	ErrInvalidSlug    = errors.New("slug tidak valid")
	ErrInvalidKind    = errors.New("jenis tenant tidak valid")
	ErrInvalidDomain  = errors.New("domain tidak valid")
	ErrInvalidAdmin   = errors.New("admin_email dan admin_password harus diisi bersamaan")
	ErrInvalidName    = errors.New("nama tenant wajib diisi")
	ErrLastDomain     = errors.New("tenant harus memiliki minimal satu domain")
)

// Tenant kinds.
const (
	KindPerpustakaan   = "perpustakaan"
	KindWebsiteSekolah = "website_sekolah"
	KindUMKM           = "umkm"
)

// Domain management/status values.
const (
	ManagedInternal   = "internal"
	ManagedCloudflare = "cloudflare"
	ManagedManual     = "manual"

	DomainActive  = "active"
	DomainPending = "pending"
	DomainError   = "error"

	CertActive   = "active"
	CertPending  = "pending"
	CertWildcard = "wildcard"
	CertManual   = "manual"
	CertError    = "error"
)

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Tenant is a tenant record from the control database.
type Tenant struct {
	ID        int64    `json:"id"`
	Slug      string   `json:"slug"`
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	DBPath    string   `json:"-"`
	UploadDir string   `json:"-"`
	Domains   []Domain `json:"domains"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
}

// Domain is a hostname mapped to a tenant along with its DNS/certificate
// automation metadata.
type Domain struct {
	Domain          string           `json:"domain"`
	Status          string           `json:"status"`
	ManagedBy       string           `json:"managed_by"`
	Proxied         bool             `json:"proxied"`
	CertStatus      string           `json:"cert_status"`
	DNSStatus       string           `json:"dns_status"`
	LastError       string           `json:"last_error,omitempty"`
	LastCheckedAt   string           `json:"last_checked_at,omitempty"`
	DNSInstructions []DNSInstruction `json:"dns_instructions,omitempty"`

	ZoneID    string   `json:"-"`
	RecordIDs []string `json:"-"`
}

// DNSInstruction is a DNS record required for a hostname.
type DNSInstruction struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

// DomainMeta holds the mutable automation metadata of a tenant domain.
type DomainMeta struct {
	Status          string
	ManagedBy       string
	Proxied         bool
	CertStatus      string
	DNSStatus       string
	LastError       string
	LastCheckedAt   string
	DNSInstructions []DNSInstruction
	ZoneID          string
	RecordIDs       []string
}

// Runtime is a tenant's live resources for one process.
type Runtime struct {
	Tenant    *Tenant
	DB        *sql.DB
	Store     *store.Store
	UploadDir string
}

// CoverDir is where the tenant's uploaded book covers live.
func (r *Runtime) CoverDir() string { return filepath.Join(r.UploadDir, "covers") }

// EbookDir is where the tenant's uploaded digital book files live.
func (r *Runtime) EbookDir() string { return filepath.Join(r.UploadDir, "ebooks") }

type runtimeCtxKey struct{}

// WithRuntime stores the resolved tenant runtime in the request context.
func WithRuntime(ctx context.Context, rt *Runtime) context.Context {
	return context.WithValue(ctx, runtimeCtxKey{}, rt)
}

// RuntimeFrom returns the tenant runtime stored in the context.
func RuntimeFrom(ctx context.Context) (*Runtime, bool) {
	rt, ok := ctx.Value(runtimeCtxKey{}).(*Runtime)
	return rt, ok
}

// MustRuntime returns the tenant runtime or panics when middleware did not
// attach one. The router's recoverer turns this into a 500 instead of ever
// falling back to another tenant's data.
func MustRuntime(ctx context.Context) *Runtime {
	rt, ok := RuntimeFrom(ctx)
	if !ok || rt == nil {
		panic("tenant runtime missing from request context")
	}
	return rt
}

// NormalizeHost lowercases a host and strips its port and trailing dot.
func NormalizeHost(host string) string { return config.NormalizeHost(host) }

// NormalizeSlug trims and lowercases a tenant slug.
func NormalizeSlug(slug string) string { return strings.ToLower(strings.TrimSpace(slug)) }

// ValidateSlug validates and normalizes a tenant slug.
func ValidateSlug(raw string) (string, error) {
	slug := NormalizeSlug(raw)
	if slug == "" || len(slug) > 64 || !slugRe.MatchString(slug) {
		return "", ErrInvalidSlug
	}
	return slug, nil
}

// ValidateKind validates and normalizes a tenant kind, defaulting to
// perpustakaan when empty.
func ValidateKind(raw string) (string, error) {
	kind := strings.ToLower(strings.TrimSpace(raw))
	if kind == "" {
		return KindPerpustakaan, nil
	}
	switch kind {
	case KindPerpustakaan, KindWebsiteSekolah, KindUMKM:
		return kind, nil
	default:
		return "", ErrInvalidKind
	}
}

// ValidateDomain validates and normalizes a tenant domain (host only, no scheme
// or path).
func ValidateDomain(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.Contains(raw, "://") || strings.ContainsAny(raw, "/?# \t\r\n@") {
		return "", ErrInvalidDomain
	}
	host := config.NormalizeHost(raw)
	if host == "" || len(host) > 253 || strings.ContainsAny(host, ":") {
		return "", ErrInvalidDomain
	}
	if strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") || strings.Contains(host, "..") {
		return "", ErrInvalidDomain
	}
	for _, r := range host {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '-') {
			return "", ErrInvalidDomain
		}
	}
	return host, nil
}
