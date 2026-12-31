// Package config loads runtime configuration from the environment.
package config

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Config holds all runtime settings for the application.
type Config struct {
	Port        string
	DBPath      string
	UploadDir   string
	TokenTTL    time.Duration
	RememberTTL time.Duration
	BcryptCost  int

	// Multi-tenant control plane and storage.
	ControlDBPath         string
	TenantsDir            string
	SeedDir               string
	PlatformDomains       []string
	DefaultDomains        []string
	DefaultTenantSlug     string
	PlatformAdminEmail    string
	PlatformAdminPassword string

	// Domain automation (Cloudflare DNS + Fly certificates).
	TenantBaseDomain   string
	CloudflareAPIToken string
	CloudflareZoneID   string
	CloudflareAPIBase  string
	CloudflareProxied  bool
	FlyAPIToken        string
	FlyAppName         string
	FlyAPIBase         string
}

// Load reads configuration from environment variables, falling back to
// development-friendly defaults.
func Load() Config {
	return Config{
		Port:        env("PORT", "8080"),
		DBPath:      env("DB_PATH", filepath.Join("data", "perpus.db")),
		UploadDir:   env("UPLOAD_DIR", filepath.Join("data", "uploads")),
		TokenTTL:    envDuration("TOKEN_TTL", 24*time.Hour),
		RememberTTL: envDuration("REMEMBER_TTL", 30*24*time.Hour),
		BcryptCost:  envInt("BCRYPT_COST", bcrypt.DefaultCost),

		ControlDBPath:         env("CONTROL_DB_PATH", filepath.Join("data", "control.db")),
		TenantsDir:            env("TENANTS_DIR", filepath.Join("data", "tenants")),
		SeedDir:               env("SEED_DIR", filepath.Join("data", "seed")),
		PlatformDomains:       envList("PLATFORM_DOMAINS", []string{"su.gradiva.test"}),
		DefaultDomains:        envList("DEFAULT_DOMAINS", []string{"demo.gradiva.test"}),
		DefaultTenantSlug:     env("DEFAULT_TENANT_SLUG", "demo"),
		PlatformAdminEmail:    env("PLATFORM_ADMIN_EMAIL", "superadmin@gradiva.test"),
		PlatformAdminPassword: env("PLATFORM_ADMIN_PASSWORD", "password"),

		TenantBaseDomain:   env("TENANT_BASE_DOMAIN", "gradiva.test"),
		CloudflareAPIToken: env("CLOUDFLARE_API_TOKEN", ""),
		CloudflareZoneID:   env("CLOUDFLARE_ZONE_ID", ""),
		CloudflareAPIBase:  env("CLOUDFLARE_API_BASE", "https://api.cloudflare.com/client/v4"),
		CloudflareProxied:  envBool("CLOUDFLARE_PROXIED", false),
		FlyAPIToken:        env("FLY_API_TOKEN", ""),
		FlyAppName:         env("FLY_APP_NAME", ""),
		FlyAPIBase:         env("FLY_API_BASE", "https://api.machines.dev"),
	}
}

// SeedDBPath is the frozen seed database cloned for new tenants.
func (c Config) SeedDBPath() string { return filepath.Join(c.SeedDir, "perpus.db") }

// SeedUploadDir is the frozen seed uploads directory cloned for new tenants.
func (c Config) SeedUploadDir() string { return filepath.Join(c.SeedDir, "uploads") }

// IsPlatformHost reports whether host belongs to the platform admin panel.
func (c Config) IsPlatformHost(host string) bool {
	normalized := NormalizeHost(host)
	if normalized == "" {
		return false
	}
	for _, domain := range c.PlatformDomains {
		if NormalizeHost(domain) == normalized {
			return true
		}
	}
	return false
}

// IsLandingHost reports whether host is the apex of the tenant base domain.
// The apex serves the agency landing page instead of a tenant.
func (c Config) IsLandingHost(host string) bool {
	base := NormalizeHost(c.TenantBaseDomain)
	h := NormalizeHost(host)
	return base != "" && h == base
}

// IsBaseDomainHost reports whether host is the tenant base domain or one of
// its subdomains.
func (c Config) IsBaseDomainHost(host string) bool {
	base := NormalizeHost(c.TenantBaseDomain)
	h := NormalizeHost(host)
	if base == "" || h == "" {
		return false
	}
	return h == base || strings.HasSuffix(h, "."+base)
}

// TenantSubdomain builds the default internal subdomain for a tenant slug.
func (c Config) TenantSubdomain(slug string) string {
	base := NormalizeHost(c.TenantBaseDomain)
	if base == "" || slug == "" {
		return ""
	}
	return slug + "." + base
}

// NormalizeHost lowercases a host and strips its port and trailing dot.
func NormalizeHost(host string) string {
	host = strings.TrimSpace(strings.ToLower(host))
	if host == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	} else if strings.Count(host, ":") == 1 {
		host = host[:strings.LastIndex(host, ":")]
	}
	return strings.TrimSuffix(host, ".")
}

// CoverDir is where uploaded book covers are stored.
func (c Config) CoverDir() string { return filepath.Join(c.UploadDir, "covers") }

// EbookDir is where uploaded digital book files are stored.
func (c Config) EbookDir() string { return filepath.Join(c.UploadDir, "ebooks") }

// TokenLifetime returns the token TTL for a session, applying sane fallbacks so
// an unset value never yields immediately-expired tokens.
func (c Config) TokenLifetime(remember bool) time.Duration {
	if remember {
		if c.RememberTTL > 0 {
			return c.RememberTTL
		}
		return 30 * 24 * time.Hour
	}
	if c.TokenTTL > 0 {
		return c.TokenTTL
	}
	return 24 * time.Hour
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

// envList parses a comma-separated environment variable into a slice. When the
// variable is unset the fallback is used; an explicitly empty value yields an
// empty slice.
func envList(key string, fallback []string) []string {
	v, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func envBool(key string, fallback bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
