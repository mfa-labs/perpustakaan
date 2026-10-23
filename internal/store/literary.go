package store

import (
	"context"
	"database/sql"
	"strings"

	"perpus/internal/models"
	"perpus/internal/timeutil"
)

const literaryColumns = `
id, user_id, title, author_name, author_class, category, content, excerpt,
is_approved, is_featured, published_at, created_at, updated_at`

func scanLiterary(sc rowScanner) (*models.LiteraryWork, error) {
	var (
		w           models.LiteraryWork
		userID      sql.NullInt64
		authorClass sql.NullString
		excerpt     sql.NullString
		publishedAt sql.NullString
	)
	if err := sc.Scan(
		&w.ID, &userID, &w.Title, &w.AuthorName, &authorClass, &w.Category, &w.Content, &excerpt,
		&w.IsApproved, &w.IsFeatured, &publishedAt, &w.CreatedAt, &w.UpdatedAt,
	); err != nil {
		return nil, err
	}
	w.UserID = nullInt64(userID)
	w.AuthorClass = nullString(authorClass)
	w.Excerpt = nullString(excerpt)
	w.PublishedAt = nullString(publishedAt)
	return &w, nil
}

// LiteraryFilter narrows a literary work listing.
type LiteraryFilter struct {
	Search   string
	Category string
	Approved *bool
	Featured bool
	Limit    int
	Offset   int
}

func (f LiteraryFilter) where() (string, []any) {
	var (
		clauses []string
		args    []any
	)
	if f.Search != "" {
		like := "%" + f.Search + "%"
		clauses = append(clauses, "(title LIKE ? OR author_name LIKE ?)")
		args = append(args, like, like)
	}
	if f.Category != "" {
		clauses = append(clauses, "category = ?")
		args = append(args, f.Category)
	}
	if f.Approved != nil {
		clauses = append(clauses, "is_approved = ?")
		args = append(args, boolToInt(*f.Approved))
	}
	if f.Featured {
		clauses = append(clauses, "is_featured = 1")
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// ListLiterary returns a page of literary works and the total.
func (s *Store) ListLiterary(ctx context.Context, f LiteraryFilter) ([]models.LiteraryWork, int, error) {
	where, args := f.where()

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM literary_works`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	order := "id DESC"
	if f.Approved != nil && *f.Approved {
		order = "published_at DESC, id DESC"
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+literaryColumns+` FROM literary_works`+where+` ORDER BY `+order+` LIMIT ? OFFSET ?`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var works []models.LiteraryWork
	for rows.Next() {
		work, err := scanLiterary(rows)
		if err != nil {
			return nil, 0, err
		}
		works = append(works, *work)
	}
	return works, total, rows.Err()
}

// LiteraryByID returns a work, or sql.ErrNoRows.
func (s *Store) LiteraryByID(ctx context.Context, id int64) (*models.LiteraryWork, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+literaryColumns+` FROM literary_works WHERE id = ?`, id)
	return scanLiterary(row)
}

// LiteraryParams are the writable fields of a literary work.
type LiteraryParams struct {
	UserID      *int64
	Title       string
	AuthorName  string
	AuthorClass *string
	Category    string
	Content     string
	Excerpt     *string
	IsApproved  bool
	IsFeatured  bool
}

// CreateLiterary inserts a literary work, publishing it when approved.
func (s *Store) CreateLiterary(ctx context.Context, p LiteraryParams) (*models.LiteraryWork, error) {
	now := timeutil.NowString()
	var published any
	if p.IsApproved {
		published = now
	}
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO literary_works
		  (user_id, title, author_name, author_class, category, content, excerpt,
		   is_approved, is_featured, published_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ptrOrNilInt64(p.UserID), p.Title, p.AuthorName, ptrOrNil(p.AuthorClass), p.Category,
		p.Content, ptrOrNil(p.Excerpt), boolToInt(p.IsApproved), boolToInt(p.IsFeatured),
		published, now, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.LiteraryByID(ctx, id)
}

// UpdateLiterary updates a work and returns the fresh record.
func (s *Store) UpdateLiterary(ctx context.Context, id int64, p LiteraryParams) (*models.LiteraryWork, error) {
	now := timeutil.NowString()
	if _, err := s.db.ExecContext(ctx, `
		UPDATE literary_works SET
		  title = ?, author_name = ?, author_class = ?, category = ?, content = ?, excerpt = ?,
		  is_approved = ?, is_featured = ?,
		  published_at = CASE WHEN ? = 1 AND published_at IS NULL THEN ? ELSE published_at END,
		  updated_at = ?
		WHERE id = ?`,
		p.Title, p.AuthorName, ptrOrNil(p.AuthorClass), p.Category, p.Content, ptrOrNil(p.Excerpt),
		boolToInt(p.IsApproved), boolToInt(p.IsFeatured),
		boolToInt(p.IsApproved), now,
		now, id,
	); err != nil {
		return nil, err
	}
	return s.LiteraryByID(ctx, id)
}

// SetLiteraryApproval approves or rejects a work.
func (s *Store) SetLiteraryApproval(ctx context.Context, id int64, approved bool) (*models.LiteraryWork, error) {
	now := timeutil.NowString()
	if approved {
		if _, err := s.db.ExecContext(ctx, `
			UPDATE literary_works
			SET is_approved = 1,
			    published_at = COALESCE(published_at, ?),
			    updated_at = ?
			WHERE id = ?`, now, now, id); err != nil {
			return nil, err
		}
	} else {
		if _, err := s.db.ExecContext(ctx, `
			UPDATE literary_works
			SET is_approved = 0, is_featured = 0, updated_at = ?
			WHERE id = ?`, now, id); err != nil {
			return nil, err
		}
	}
	return s.LiteraryByID(ctx, id)
}

// SetLiteraryFeatured toggles the featured flag.
func (s *Store) SetLiteraryFeatured(ctx context.Context, id int64, featured bool) (*models.LiteraryWork, error) {
	if _, err := s.db.ExecContext(ctx,
		`UPDATE literary_works SET is_featured = ?, updated_at = ? WHERE id = ?`,
		boolToInt(featured), timeutil.NowString(), id,
	); err != nil {
		return nil, err
	}
	return s.LiteraryByID(ctx, id)
}

// DeleteLiterary removes a work.
func (s *Store) DeleteLiterary(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM literary_works WHERE id = ?`, id)
	return err
}

func ptrOrNilInt64(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}
