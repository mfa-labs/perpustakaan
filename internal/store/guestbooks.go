package store

import (
	"context"
	"database/sql"
	"strings"

	"perpus/internal/models"
	"perpus/internal/timeutil"
)

const guestBookColumns = `id, name, school_class, visit_type, message, is_approved, created_at, updated_at`

func scanGuestBook(sc rowScanner) (*models.GuestBook, error) {
	var (
		g           models.GuestBook
		schoolClass sql.NullString
	)
	if err := sc.Scan(
		&g.ID, &g.Name, &schoolClass, &g.VisitType, &g.Message, &g.IsApproved, &g.CreatedAt, &g.UpdatedAt,
	); err != nil {
		return nil, err
	}
	g.SchoolClass = nullString(schoolClass)
	return &g, nil
}

// GuestBookFilter narrows a guest book listing.
type GuestBookFilter struct {
	Search    string
	VisitType string
	Approved  *bool
	Limit     int
	Offset    int
}

func (f GuestBookFilter) where() (string, []any) {
	var (
		clauses []string
		args    []any
	)
	if f.Search != "" {
		like := "%" + f.Search + "%"
		clauses = append(clauses, "(name LIKE ? OR message LIKE ?)")
		args = append(args, like, like)
	}
	if f.VisitType != "" {
		clauses = append(clauses, "visit_type = ?")
		args = append(args, f.VisitType)
	}
	if f.Approved != nil {
		clauses = append(clauses, "is_approved = ?")
		args = append(args, boolToInt(*f.Approved))
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// ListGuestBooks returns a page of guest book entries and the total.
func (s *Store) ListGuestBooks(ctx context.Context, f GuestBookFilter) ([]models.GuestBook, int, error) {
	where, args := f.where()

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM guest_books`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT `+guestBookColumns+` FROM guest_books`+where+` ORDER BY id DESC LIMIT ? OFFSET ?`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var entries []models.GuestBook
	for rows.Next() {
		entry, err := scanGuestBook(rows)
		if err != nil {
			return nil, 0, err
		}
		entries = append(entries, *entry)
	}
	return entries, total, rows.Err()
}

// GuestBookByID returns an entry, or sql.ErrNoRows.
func (s *Store) GuestBookByID(ctx context.Context, id int64) (*models.GuestBook, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+guestBookColumns+` FROM guest_books WHERE id = ?`, id)
	return scanGuestBook(row)
}

// GuestBookParams are the fields for a new entry.
type GuestBookParams struct {
	Name        string
	SchoolClass *string
	VisitType   string
	Message     string
	IsApproved  bool
}

// CreateGuestBook inserts a guest book entry.
func (s *Store) CreateGuestBook(ctx context.Context, p GuestBookParams) (*models.GuestBook, error) {
	now := timeutil.NowString()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO guest_books (name, school_class, visit_type, message, is_approved, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.Name, ptrOrNil(p.SchoolClass), p.VisitType, p.Message, boolToInt(p.IsApproved), now, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GuestBookByID(ctx, id)
}

// SetGuestBookApproval updates an entry's moderation flag.
func (s *Store) SetGuestBookApproval(ctx context.Context, id int64, approved bool) (*models.GuestBook, error) {
	if _, err := s.db.ExecContext(ctx,
		`UPDATE guest_books SET is_approved = ?, updated_at = ? WHERE id = ?`,
		boolToInt(approved), timeutil.NowString(), id,
	); err != nil {
		return nil, err
	}
	return s.GuestBookByID(ctx, id)
}
