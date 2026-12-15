package store

import (
	"context"
	"database/sql"
	"strings"

	"perpus/internal/models"
	"perpus/internal/timeutil"
)

const digitalBookSelect = `
SELECT d.id, d.title, d.author, d.directory, d.description, d.file_name, d.file_path,
       d.file_size, d.mime_type, d.url, d.uploaded_by, d.created_at, d.updated_at, u.name
FROM digital_books d
LEFT JOIN users u ON u.id = d.uploaded_by`

func scanDigitalBook(sc rowScanner) (*models.DigitalBook, error) {
	var (
		book        models.DigitalBook
		description sql.NullString
		uploadedBy  sql.NullInt64
		uploader    sql.NullString
	)
	if err := sc.Scan(
		&book.ID, &book.Title, &book.Author, &book.Directory, &description,
		&book.FileName, &book.FilePath, &book.FileSize, &book.MimeType, &book.URL,
		&uploadedBy, &book.CreatedAt, &book.UpdatedAt, &uploader,
	); err != nil {
		return nil, err
	}
	book.Description = nullString(description)
	book.UploadedBy = nullInt64(uploadedBy)
	book.UploadedByName = nullString(uploader)
	return &book, nil
}

// DigitalBookFilter narrows a digital book listing.
type DigitalBookFilter struct {
	Search    string
	Directory string
	Limit     int
	Offset    int
}

func (f DigitalBookFilter) where() (string, []any) {
	var (
		clauses []string
		args    []any
	)
	if f.Search != "" {
		like := "%" + f.Search + "%"
		clauses = append(clauses, "(d.title LIKE ? OR d.author LIKE ? OR d.file_name LIKE ? OR d.url LIKE ?)")
		args = append(args, like, like, like, like)
	}
	if f.Directory != "" {
		clauses = append(clauses, "d.directory = ?")
		args = append(args, f.Directory)
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// ListDigitalBooks returns a page of digital books and the total matching the
// filter.
func (s *Store) ListDigitalBooks(ctx context.Context, f DigitalBookFilter) ([]models.DigitalBook, int, error) {
	where, args := f.where()

	var total int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM digital_books d`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx,
		digitalBookSelect+where+` ORDER BY d.id DESC LIMIT ? OFFSET ?`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var books []models.DigitalBook
	for rows.Next() {
		book, err := scanDigitalBook(rows)
		if err != nil {
			return nil, 0, err
		}
		books = append(books, *book)
	}
	return books, total, rows.Err()
}

// DigitalBookDirectories lists the distinct directories with their book counts.
func (s *Store) DigitalBookDirectories(ctx context.Context) ([]models.DigitalBookDirectory, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT directory, COUNT(*)
		FROM digital_books
		GROUP BY directory
		ORDER BY directory COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dirs []models.DigitalBookDirectory
	for rows.Next() {
		var dir models.DigitalBookDirectory
		if err := rows.Scan(&dir.Name, &dir.Count); err != nil {
			return nil, err
		}
		dirs = append(dirs, dir)
	}
	return dirs, rows.Err()
}

// DigitalBookByID returns a digital book or sql.ErrNoRows.
func (s *Store) DigitalBookByID(ctx context.Context, id int64) (*models.DigitalBook, error) {
	row := s.db.QueryRowContext(ctx, digitalBookSelect+` WHERE d.id = ?`, id)
	return scanDigitalBook(row)
}

// DigitalBookParams are the writable fields of a digital book.
type DigitalBookParams struct {
	Title       string
	Author      string
	Directory   string
	Description *string
	FileName    string
	FilePath    string
	FileSize    int64
	MimeType    string
	URL         string
	UploadedBy  *int64
}

// CreateDigitalBook inserts a digital book and returns it.
func (s *Store) CreateDigitalBook(ctx context.Context, p DigitalBookParams) (*models.DigitalBook, error) {
	now := timeutil.NowString()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO digital_books
		  (title, author, directory, description, file_name, file_path, file_size,
		   mime_type, url, uploaded_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.Title, p.Author, p.Directory, ptrOrNil(p.Description), p.FileName,
		p.FilePath, p.FileSize, p.MimeType, p.URL, ptrOrNilInt64(p.UploadedBy), now, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.DigitalBookByID(ctx, id)
}

// UpdateDigitalBook edits a digital book. When p.FilePath is non-empty the
// stored file metadata is replaced as well.
func (s *Store) UpdateDigitalBook(ctx context.Context, id int64, p DigitalBookParams) (*models.DigitalBook, error) {
	now := timeutil.NowString()
	query := `UPDATE digital_books SET title = ?, author = ?, directory = ?, description = ?, url = ?, updated_at = ?`
	args := []any{p.Title, p.Author, p.Directory, ptrOrNil(p.Description), p.URL, now}
	if p.URL != "" {
		query += `, file_name = '', file_path = '', file_size = 0, mime_type = ''`
	} else if p.FilePath != "" {
		query += `, file_name = ?, file_path = ?, file_size = ?, mime_type = ?`
		args = append(args, p.FileName, p.FilePath, p.FileSize, p.MimeType)
	}
	query += ` WHERE id = ?`
	args = append(args, id)

	if _, err := s.db.ExecContext(ctx, query, args...); err != nil {
		return nil, err
	}
	return s.DigitalBookByID(ctx, id)
}

// DeleteDigitalBook removes a digital book row.
func (s *Store) DeleteDigitalBook(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM digital_books WHERE id = ?`, id)
	return err
}
