package store

import (
	"context"
	"database/sql"
	"strings"

	"perpus/internal/models"
	"perpus/internal/timeutil"
)

const userColumns = `id, nisn, role, name, email, email_verified_at, password, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(sc rowScanner) (*models.User, error) {
	var (
		u        models.User
		nisn     sql.NullString
		verified sql.NullString
	)
	if err := sc.Scan(
		&u.ID, &nisn, &u.Role, &u.Name, &u.Email, &verified, &u.Password, &u.CreatedAt, &u.UpdatedAt,
	); err != nil {
		return nil, err
	}
	u.NISN = nullString(nisn)
	u.EmailVerifiedAt = nullString(verified)
	return &u, nil
}

// UserByID returns the user with the given id, or sql.ErrNoRows.
func (s *Store) UserByID(ctx context.Context, id int64) (*models.User, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE id = ?`, id)
	return scanUser(row)
}

// UserByEmail returns the user with the given email, or sql.ErrNoRows.
func (s *Store) UserByEmail(ctx context.Context, email string) (*models.User, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE email = ?`, email)
	return scanUser(row)
}

// UserByNISN returns the user with the given NISN, or sql.ErrNoRows.
func (s *Store) UserByNISN(ctx context.Context, nisn string) (*models.User, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE nisn = ?`, nisn)
	return scanUser(row)
}

// UserByTokenHash returns the user owning a non-expired token, or sql.ErrNoRows.
func (s *Store) UserByTokenHash(ctx context.Context, hash string) (*models.User, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.nisn, u.role, u.name, u.email, u.email_verified_at, u.password, u.created_at, u.updated_at
		FROM auth_tokens t
		JOIN users u ON u.id = t.user_id
		WHERE t.token_hash = ? AND t.expires_at > ?`,
		hash, timeutil.NowString(),
	)
	return scanUser(row)
}

// CreateToken persists a token hash for a user.
func (s *Store) CreateToken(ctx context.Context, userID int64, hash string, remember bool, expiresAt string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO auth_tokens (user_id, token_hash, remember, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		userID, hash, boolToInt(remember), expiresAt, timeutil.NowString(),
	)
	return err
}

// TouchToken records the last time a token was used.
func (s *Store) TouchToken(ctx context.Context, hash string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE auth_tokens SET last_used_at = ? WHERE token_hash = ?`,
		timeutil.NowString(), hash)
	return err
}

// DeleteToken revokes a single token.
func (s *Store) DeleteToken(ctx context.Context, hash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM auth_tokens WHERE token_hash = ?`, hash)
	return err
}

// DeleteExpiredTokens removes tokens whose expiry has passed.
func (s *Store) DeleteExpiredTokens(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM auth_tokens WHERE expires_at <= ?`, timeutil.NowString())
	return err
}

// UserFilter narrows a user listing.
type UserFilter struct {
	Search string
	Role   string
	Limit  int
	Offset int
}

func (f UserFilter) where() (string, []any) {
	var (
		clauses []string
		args    []any
	)
	if f.Search != "" {
		like := "%" + f.Search + "%"
		clauses = append(clauses, "(name LIKE ? OR email LIKE ? OR nisn LIKE ?)")
		args = append(args, like, like, like)
	}
	if f.Role != "" {
		clauses = append(clauses, "role = ?")
		args = append(args, f.Role)
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// ListUsers returns a page of users and the total matching the filter.
func (s *Store) ListUsers(ctx context.Context, f UserFilter) ([]models.User, int, error) {
	where, args := f.where()

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT ` + userColumns + ` FROM users` + where + ` ORDER BY name ASC LIMIT ? OFFSET ?`
	rows, err := s.db.QueryContext(ctx, query, append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, *u)
	}
	return users, total, rows.Err()
}

// CreateUserParams are the fields required to create a user.
type CreateUserParams struct {
	NISN         *string
	Name         string
	Email        string
	Role         string
	PasswordHash string
}

// CreateUser inserts a user and returns it.
func (s *Store) CreateUser(ctx context.Context, p CreateUserParams) (*models.User, error) {
	now := timeutil.NowString()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO users (nisn, role, name, email, password, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ptrOrNil(p.NISN), p.Role, p.Name, p.Email, p.PasswordHash, now, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.UserByID(ctx, id)
}

// UpdateUserParams are the mutable fields of a user. A nil PasswordHash leaves
// the password unchanged.
type UpdateUserParams struct {
	NISN         *string
	Name         string
	Email        string
	Role         string
	PasswordHash *string
}

// UpdateUser updates a user and returns the fresh record.
func (s *Store) UpdateUser(ctx context.Context, id int64, p UpdateUserParams) (*models.User, error) {
	now := timeutil.NowString()
	if p.PasswordHash != nil {
		if _, err := s.db.ExecContext(ctx,
			`UPDATE users SET nisn = ?, role = ?, name = ?, email = ?, password = ?, updated_at = ? WHERE id = ?`,
			ptrOrNil(p.NISN), p.Role, p.Name, p.Email, *p.PasswordHash, now, id,
		); err != nil {
			return nil, err
		}
	} else {
		if _, err := s.db.ExecContext(ctx,
			`UPDATE users SET nisn = ?, role = ?, name = ?, email = ?, updated_at = ? WHERE id = ?`,
			ptrOrNil(p.NISN), p.Role, p.Name, p.Email, now, id,
		); err != nil {
			return nil, err
		}
	}
	return s.UserByID(ctx, id)
}

// UpdateUserPassword sets a new password hash for a user.
func (s *Store) UpdateUserPassword(ctx context.Context, id int64, hash string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE users SET password = ?, updated_at = ? WHERE id = ?`,
		hash, timeutil.NowString(), id)
	return err
}

// EmailExists reports whether another user already uses the email.
func (s *Store) EmailExists(ctx context.Context, email string, excludeID int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM users WHERE email = ? AND id <> ?`, email, excludeID).Scan(&n)
	return n > 0, err
}

// NISNExists reports whether another user already uses the NISN.
func (s *Store) NISNExists(ctx context.Context, nisn string, excludeID int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM users WHERE nisn = ? AND id <> ?`, nisn, excludeID).Scan(&n)
	return n > 0, err
}

// CountUsersByRole counts users with a given role.
func (s *Store) CountUsersByRole(ctx context.Context, role string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = ?`, role).Scan(&n)
	return n, err
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
