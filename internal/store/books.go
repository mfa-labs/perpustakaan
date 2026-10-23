package store

import (
	"context"
	"database/sql"
	"strings"

	"perpus/internal/models"
	"perpus/internal/timeutil"
)

const bookSelect = `
SELECT b.id, b.category_id, b.title, b.author, b.publisher, b.year, b.isbn, b.edition,
       b.language, b.page_count, b.cover_image, b.synopsis, b.stock, b.created_at, b.updated_at,
       b.stock - (SELECT COUNT(*) FROM loans l WHERE l.book_id = b.id AND l.status = 'active'),
       c.id, c.name, c.slug, c.description, c.created_at, c.updated_at
FROM books b
JOIN categories c ON c.id = b.category_id`

func scanBook(sc rowScanner) (*models.Book, error) {
	var (
		b          models.Book
		edition    sql.NullString
		pageCount  sql.NullInt64
		coverImage sql.NullString
		synopsis   sql.NullString
		catDesc    sql.NullString
		cat        models.Category
	)
	if err := sc.Scan(
		&b.ID, &b.CategoryID, &b.Title, &b.Author, &b.Publisher, &b.Year, &b.ISBN, &edition,
		&b.Language, &pageCount, &coverImage, &synopsis, &b.Stock, &b.CreatedAt, &b.UpdatedAt,
		&b.AvailableStock,
		&cat.ID, &cat.Name, &cat.Slug, &catDesc, &cat.CreatedAt, &cat.UpdatedAt,
	); err != nil {
		return nil, err
	}
	b.Edition = nullString(edition)
	b.PageCount = nullInt(pageCount)
	b.CoverImage = nullString(coverImage)
	b.Synopsis = nullString(synopsis)
	cat.Description = derefString(catDesc)
	b.Category = &cat
	return &b, nil
}

// BookFilter narrows a book listing.
type BookFilter struct {
	Search        string
	CategoryID    int64
	OnlyInStock   bool
	EmptyStock    bool
	AvailableOnly bool
	Limit         int
	Offset        int
}

func (f BookFilter) where() (string, []any) {
	var (
		clauses []string
		args    []any
	)
	if f.Search != "" {
		like := "%" + f.Search + "%"
		clauses = append(clauses, "(b.title LIKE ? OR b.author LIKE ? OR b.isbn LIKE ?)")
		args = append(args, like, like, like)
	}
	if f.CategoryID > 0 {
		clauses = append(clauses, "b.category_id = ?")
		args = append(args, f.CategoryID)
	}
	if f.OnlyInStock {
		clauses = append(clauses, "b.stock > 0")
	}
	if f.EmptyStock {
		clauses = append(clauses, "b.stock = 0")
	}
	if f.AvailableOnly {
		clauses = append(clauses,
			"(b.stock - (SELECT COUNT(*) FROM loans l2 WHERE l2.book_id = b.id AND l2.status = 'active')) > 0")
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// ListBooks returns a page of books and the total matching the filter.
func (s *Store) ListBooks(ctx context.Context, f BookFilter) ([]models.Book, int, error) {
	where, args := f.where()

	var total int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM books b`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx, bookSelect+where+` ORDER BY b.id DESC LIMIT ? OFFSET ?`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, 0, err
		}
		books = append(books, *b)
	}
	return books, total, rows.Err()
}

// BookByID returns a book with its category, or sql.ErrNoRows.
func (s *Store) BookByID(ctx context.Context, id int64) (*models.Book, error) {
	row := s.db.QueryRowContext(ctx, bookSelect+` WHERE b.id = ?`, id)
	return scanBook(row)
}

// BookParams are the writable fields of a book.
type BookParams struct {
	CategoryID int64
	Title      string
	Author     string
	Publisher  string
	Year       int
	ISBN       string
	Edition    *string
	Language   string
	PageCount  *int
	CoverImage *string
	Synopsis   *string
	Stock      int
}

// CreateBook inserts a book and returns it with its category.
func (s *Store) CreateBook(ctx context.Context, p BookParams) (*models.Book, error) {
	now := timeutil.NowString()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO books
		  (category_id, title, author, publisher, year, isbn, edition, language,
		   page_count, cover_image, synopsis, stock, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.CategoryID, p.Title, p.Author, p.Publisher, p.Year, p.ISBN, ptrOrNil(p.Edition),
		p.Language, ptrOrNilInt(p.PageCount), ptrOrNil(p.CoverImage), ptrOrNil(p.Synopsis),
		p.Stock, now, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.BookByID(ctx, id)
}

// UpdateBook updates a book. A nil CoverImage leaves the existing cover intact.
func (s *Store) UpdateBook(ctx context.Context, id int64, p BookParams) (*models.Book, error) {
	now := timeutil.NowString()

	query := `UPDATE books SET category_id = ?, title = ?, author = ?, publisher = ?, year = ?,
	          isbn = ?, edition = ?, language = ?, page_count = ?, synopsis = ?, stock = ?, updated_at = ?`
	args := []any{
		p.CategoryID, p.Title, p.Author, p.Publisher, p.Year, p.ISBN, ptrOrNil(p.Edition),
		p.Language, ptrOrNilInt(p.PageCount), ptrOrNil(p.Synopsis), p.Stock, now,
	}
	if p.CoverImage != nil {
		query += `, cover_image = ?`
		args = append(args, *p.CoverImage)
	}
	query += ` WHERE id = ?`
	args = append(args, id)

	if _, err := s.db.ExecContext(ctx, query, args...); err != nil {
		return nil, err
	}
	return s.BookByID(ctx, id)
}

// DeleteBook removes a book; its loans and fines cascade.
func (s *Store) DeleteBook(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM books WHERE id = ?`, id)
	return err
}

// ISBNExists reports whether another book already uses the ISBN.
func (s *Store) ISBNExists(ctx context.Context, isbn string, excludeID int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM books WHERE isbn = ? AND id <> ?`, isbn, excludeID).Scan(&n)
	return n > 0, err
}

// CategoryExists reports whether a category id exists.
func (s *Store) CategoryExists(ctx context.Context, id int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM categories WHERE id = ?`, id).Scan(&n)
	return n > 0, err
}

// CountBooks returns the number of catalogue titles.
func (s *Store) CountBooks(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM books`).Scan(&n)
	return n, err
}

// TotalStock returns the sum of all book copies.
func (s *Store) TotalStock(ctx context.Context) (int, error) {
	var n sql.NullInt64
	if err := s.db.QueryRowContext(ctx, `SELECT SUM(stock) FROM books`).Scan(&n); err != nil {
		return 0, err
	}
	return int(n.Int64), nil
}

// AvailableCopies returns a book's stock minus its active loans.
func (s *Store) AvailableCopies(ctx context.Context, bookID int64) (int, error) {
	var available int
	err := s.db.QueryRowContext(ctx, `
		SELECT stock - (SELECT COUNT(*) FROM loans l WHERE l.book_id = b.id AND l.status = 'active')
		FROM books b WHERE b.id = ?`, bookID).Scan(&available)
	return available, err
}

func ptrOrNilInt(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullInt(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int64)
	return &n
}
