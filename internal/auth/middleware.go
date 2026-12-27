package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"perpus/internal/httpx"
	"perpus/internal/models"
)

type userCtxKey struct{}

// WithUser returns a context carrying the authenticated user.
func WithUser(ctx context.Context, u *models.User) context.Context {
	return context.WithValue(ctx, userCtxKey{}, u)
}

// User returns the authenticated user stored in the context.
func User(ctx context.Context) (*models.User, bool) {
	u, ok := ctx.Value(userCtxKey{}).(*models.User)
	return u, ok
}

// TokenStore is the subset of the store the auth middleware depends on.
type TokenStore interface {
	UserByTokenHash(ctx context.Context, hash string) (*models.User, error)
	TouchToken(ctx context.Context, hash string) error
}

// TokenStoreProvider resolves the tenant-scoped token store for a request.
type TokenStoreProvider func(ctx context.Context) (TokenStore, error)

// Middleware authenticates requests carrying a valid `Authorization: Bearer`
// token, loading the user into the request context. Invalid or missing tokens
// yield 401.
func Middleware(provider TokenStoreProvider) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := BearerToken(r)
			if token == "" {
				httpx.Error(w, http.StatusUnauthorized, "Unauthenticated.")
				return
			}
			st, err := provider(r.Context())
			if err != nil {
				httpx.Error(w, http.StatusInternalServerError, "Terjadi kesalahan pada server.")
				return
			}
			hash := HashToken(token)
			user, err := st.UserByTokenHash(r.Context(), hash)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					httpx.Error(w, http.StatusUnauthorized, "Unauthenticated.")
					return
				}
				httpx.Error(w, http.StatusInternalServerError, "Terjadi kesalahan pada server.")
				return
			}
			_ = st.TouchToken(r.Context(), hash)
			next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
		})
	}
}

// Optional loads the authenticated user when a valid token is present but never
// rejects the request. It is used by public endpoints that behave differently
// for signed-in users (for example, attributing a submission).
func Optional(provider TokenStoreProvider) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := BearerToken(r)
			if token == "" {
				next.ServeHTTP(w, r)
				return
			}
			st, err := provider(r.Context())
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			hash := HashToken(token)
			user, err := st.UserByTokenHash(r.Context(), hash)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			_ = st.TouchToken(r.Context(), hash)
			next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
		})
	}
}

// RequireRole authorizes the authenticated user against the allowed roles,
// returning 403 when none match.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := User(r.Context())
			if !ok {
				httpx.Error(w, http.StatusUnauthorized, "Unauthenticated.")
				return
			}
			for _, role := range roles {
				if user.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			httpx.Error(w, http.StatusForbidden, "Unauthorized")
		})
	}
}

// BearerToken extracts the bearer token from the Authorization header.
func BearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	const prefix = "bearer "
	if len(header) > len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) {
		return strings.TrimSpace(header[len(prefix):])
	}
	return ""
}
