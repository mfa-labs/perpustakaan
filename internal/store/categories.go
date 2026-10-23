package store

import (
	"context"
	"database/sql"
	"strings"
	"unicode"

	"perpus/internal/models"
	"perpus/internal/timeutil"
)

const categoryColumns = `id, name, slug, description, created_at, updated_at`

func scanCategory(sc rowScanner) (*models.Category, error) {
	var (
		c    models.Category
		desc sql.NullString
	)
	if err := sc.Scan(&c.ID, &c.Name, &c.Slug, &desc, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}
	c.Description = derefString(desc)
	return &c, nil
}

// ListCategories returns a page of categories with their book counts.
func (s *Store) ListCategories(ctx context.Context, search string, limit, offset int) ([]models.Category, int, error) {
	where := ""
	var args []any
	if search != "" {
		where = " WHERE c.name LIKE ? OR c.description LIKE ?"
		like := "%" + search + "%"
		args = append(args, like, like)
	}

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM categories c`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT c.id, c.name, c.slug, c.description, c.created_at, c.updated_at,
		       (SELECT COUNT(*) FROM books b WHERE b.category_id = c.id)
		FROM categories c` + where + `
		ORDER BY c.name ASC LIMIT ? OFFSET ?`
	rows, err := s.db.QueryContext(ctx, query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var (
			c     models.Category
			desc  sql.NullString
			books int
		)
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &desc, &c.CreatedAt, &c.UpdatedAt, &books); err != nil {
			return nil, 0, err
		}
		c.Description = derefString(desc)
		c.BooksCount = books
		categories = append(categories, c)
	}
	return categories, total, rows.Err()
}

// CountCategories counts all categories.
func (s *Store) CountCategories(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM categories`).Scan(&n)
	return n, err
}

// AllCategories returns every category ordered by name (for select inputs).
func (s *Store) AllCategories(ctx context.Context) ([]models.Category, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+categoryColumns+` FROM categories ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		categories = append(categories, *c)
	}
	return categories, rows.Err()
}

// CategoryByID returns a category, or sql.ErrNoRows.
func (s *Store) CategoryByID(ctx context.Context, id int64) (*models.Category, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+categoryColumns+` FROM categories WHERE id = ?`, id)
	return scanCategory(row)
}

// CreateCategoryParams are the fields for a new category.
type CreateCategoryParams struct {
	Name        string
	Description string
}

// CreateCategory inserts a category, generating its slug from the name.
func (s *Store) CreateCategory(ctx context.Context, p CreateCategoryParams) (*models.Category, error) {
	now := timeutil.NowString()
	slug := slugify(p.Name)
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO categories (name, slug, description, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`,
		p.Name, slug, valOrNil(p.Description), now, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.CategoryByID(ctx, id)
}

// UpdateCategory updates a category's name and description.
func (s *Store) UpdateCategory(ctx context.Context, id int64, p CreateCategoryParams) (*models.Category, error) {
	now := timeutil.NowString()
	if _, err := s.db.ExecContext(ctx, `
		UPDATE categories SET name = ?, description = ?, updated_at = ? WHERE id = ?`,
		p.Name, valOrNil(p.Description), now, id,
	); err != nil {
		return nil, err
	}
	return s.CategoryByID(ctx, id)
}

// DeleteCategory removes a category; its books cascade.
func (s *Store) DeleteCategory(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM categories WHERE id = ?`, id)
	return err
}

// CategorySlugExists reports whether a slug is already taken.
func (s *Store) CategorySlugExists(ctx context.Context, slug string, excludeID int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM categories WHERE slug = ? AND id <> ?`, slug, excludeID).Scan(&n)
	return n > 0, err
}

// CategoryIDByName returns the id of a category with the given name, creating
// it when it does not exist. Used by the CSV book importer.
func (s *Store) CategoryIDByName(ctx context.Context, name string) (int64, error) {
	name = strings.TrimSpace(name)
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT id FROM categories WHERE name = ?`, name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}

	now := timeutil.NowString()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO categories (name, slug, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		name, slugify(name), now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// BookCountForCategory counts books in a category.
func (s *Store) BookCountForCategory(ctx context.Context, categoryID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM books WHERE category_id = ?`, categoryID).Scan(&n)
	return n, err
}

// slugify mirrors Laravel's Str::slug closely enough for category names.
func slugify(value string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
