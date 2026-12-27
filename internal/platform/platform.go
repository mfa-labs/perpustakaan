// Package platform implements the SaaS control-panel admin API: platform admin
// authentication and tenant management.
package platform

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"perpus/internal/auth"
	"perpus/internal/config"
	"perpus/internal/domain"
	"perpus/internal/httpx"
	"perpus/internal/tenant"
	"perpus/internal/timeutil"
)

// Admin is a platform-level administrator stored in the control database.
type Admin struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Password  string `json:"-"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// Store reads platform admins and tokens from the control database.
type Store struct {
	db *sql.DB
}

// NewStore returns a platform Store backed by the control database.
func NewStore(db *sql.DB) *Store { return &Store{db: db} }

const adminColumns = `id, name, email, password, created_at, updated_at`

type scanner interface {
	Scan(dest ...any) error
}

func scanAdmin(sc scanner) (*Admin, error) {
	var a Admin
	if err := sc.Scan(&a.ID, &a.Name, &a.Email, &a.Password, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return nil, err
	}
	return &a, nil
}

// AdminByEmail returns the platform admin with the given email.
func (s *Store) AdminByEmail(ctx context.Context, email string) (*Admin, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+adminColumns+` FROM platform_admins WHERE email = ?`, email)
	return scanAdmin(row)
}

// AdminByTokenHash returns the admin owning a non-expired platform token.
func (s *Store) AdminByTokenHash(ctx context.Context, hash string) (*Admin, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT a.id, a.name, a.email, a.password, a.created_at, a.updated_at
		FROM platform_tokens t
		JOIN platform_admins a ON a.id = t.admin_id
		WHERE t.token_hash = ? AND t.expires_at > ?`,
		hash, timeutil.NowString(),
	)
	return scanAdmin(row)
}

// CreateToken persists a hashed platform token.
func (s *Store) CreateToken(ctx context.Context, adminID int64, hash, expiresAt string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO platform_tokens (admin_id, token_hash, expires_at, created_at)
		VALUES (?, ?, ?, ?)`,
		adminID, hash, expiresAt, timeutil.NowString(),
	)
	return err
}

// TouchToken records the latest token usage time.
func (s *Store) TouchToken(ctx context.Context, hash string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE platform_tokens SET last_used_at = ? WHERE token_hash = ?`,
		timeutil.NowString(), hash)
	return err
}

// DeleteToken revokes a platform token.
func (s *Store) DeleteToken(ctx context.Context, hash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM platform_tokens WHERE token_hash = ?`, hash)
	return err
}

// Handler serves the platform admin pages' API.
type Handler struct {
	cfg     config.Config
	mgr     *tenant.Manager
	store   *Store
	domains *domain.Service
}

// New returns a platform Handler.
func New(cfg config.Config, mgr *tenant.Manager) *Handler {
	return &Handler{
		cfg:     cfg,
		mgr:     mgr,
		store:   NewStore(mgr.ControlDB()),
		domains: domain.New(cfg, mgr),
	}
}

type adminCtxKey struct{}

func withAdmin(ctx context.Context, a *Admin) context.Context {
	return context.WithValue(ctx, adminCtxKey{}, a)
}

// CurrentAdmin returns the authenticated platform admin from the context.
func CurrentAdmin(ctx context.Context) (*Admin, bool) {
	a, ok := ctx.Value(adminCtxKey{}).(*Admin)
	return a, ok
}

// RequireAdmin authenticates platform admin bearer tokens.
func (h *Handler) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := auth.BearerToken(r)
		if token == "" {
			httpx.Error(w, http.StatusUnauthorized, "Unauthenticated.")
			return
		}
		hash := auth.HashToken(token)
		admin, err := h.store.AdminByTokenHash(r.Context(), hash)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				httpx.Error(w, http.StatusUnauthorized, "Unauthenticated.")
				return
			}
			httpx.Error(w, http.StatusInternalServerError, "Terjadi kesalahan pada server.")
			return
		}
		_ = h.store.TouchToken(r.Context(), hash)
		next.ServeHTTP(w, r.WithContext(withAdmin(r.Context(), admin)))
	})
}
