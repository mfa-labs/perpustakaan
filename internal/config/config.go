// Package config loads runtime configuration from the environment.
package config

import (
	"os"
	"path/filepath"
	"strconv"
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
	}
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
