package store

import (
	"context"
	"database/sql"
	"strings"

	"perpus/internal/models"
	"perpus/internal/timeutil"
)

const fineSelect = `
SELECT f.id, f.loan_id, f.user_id, f.amount, f.paid, f.paid_at, f.created_at, f.updated_at,
       u.id, u.nisn, u.role, u.name, u.email, u.email_verified_at, u.password, u.created_at, u.updated_at,
       l.id, l.user_id, l.book_id, l.loan_date, l.due_date, l.return_date, l.extension_count,
       l.status, l.created_at, l.updated_at,
       b.id, b.category_id, b.title, b.author, b.publisher, b.year, b.isbn, b.edition, b.language,
       b.page_count, b.cover_image, b.synopsis, b.stock, b.created_at, b.updated_at
FROM fines f
JOIN users u ON u.id = f.user_id
JOIN loans l ON l.id = f.loan_id
JOIN books b ON b.id = l.book_id`

func scanFine(sc rowScanner) (*models.Fine, error) {
	var (
		f          models.Fine
		paidAt     sql.NullString
		u          models.User
		nisn       sql.NullString
		verified   sql.NullString
		l          models.Loan
		returnDate sql.NullString
		b          models.Book
		edition    sql.NullString
		pageCount  sql.NullInt64
		coverImage sql.NullString
		synopsis   sql.NullString
	)
	if err := sc.Scan(
		&f.ID, &f.LoanID, &f.UserID, &f.Amount, &f.Paid, &paidAt, &f.CreatedAt, &f.UpdatedAt,
		&u.ID, &nisn, &u.Role, &u.Name, &u.Email, &verified, &u.Password, &u.CreatedAt, &u.UpdatedAt,
		&l.ID, &l.UserID, &l.BookID, &l.LoanDate, &l.DueDate, &returnDate, &l.ExtensionCount,
		&l.Status, &l.CreatedAt, &l.UpdatedAt,
		&b.ID, &b.CategoryID, &b.Title, &b.Author, &b.Publisher, &b.Year, &b.ISBN, &edition,
		&b.Language, &pageCount, &coverImage, &synopsis, &b.Stock, &b.CreatedAt, &b.UpdatedAt,
	); err != nil {
		return nil, err
	}
	f.PaidAt = nullString(paidAt)
	u.NISN = nullString(nisn)
	u.EmailVerifiedAt = nullString(verified)
	l.ReturnDate = nullString(returnDate)
	b.Edition = nullString(edition)
	b.PageCount = nullInt(pageCount)
	b.CoverImage = nullString(coverImage)
	b.Synopsis = nullString(synopsis)
	l.Book = &b
	f.User = &u
	f.Loan = &l
	return &f, nil
}

// FineFilter narrows a fine listing.
type FineFilter struct {
	Search string
	// Paid filters by settlement when non-nil.
	Paid   *bool
	UserID int64
	Limit  int
	Offset int
}

func (f FineFilter) where() (string, []any) {
	var (
		clauses []string
		args    []any
	)
	if f.Search != "" {
		like := "%" + f.Search + "%"
		clauses = append(clauses, "(u.name LIKE ? OR b.title LIKE ?)")
		args = append(args, like, like)
	}
	if f.Paid != nil {
		clauses = append(clauses, "f.paid = ?")
		args = append(args, boolToInt(*f.Paid))
	}
	if f.UserID > 0 {
		clauses = append(clauses, "f.user_id = ?")
		args = append(args, f.UserID)
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// ListFines returns a page of fines and the total matching the filter.
func (s *Store) ListFines(ctx context.Context, f FineFilter) ([]models.Fine, int, error) {
	where, args := f.where()

	countQuery := `SELECT COUNT(*) FROM fines f
	               JOIN users u ON u.id = f.user_id
	               JOIN loans l ON l.id = f.loan_id
	               JOIN books b ON b.id = l.book_id` + where
	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx, fineSelect+where+` ORDER BY f.id DESC LIMIT ? OFFSET ?`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var fines []models.Fine
	for rows.Next() {
		fine, err := scanFine(rows)
		if err != nil {
			return nil, 0, err
		}
		fines = append(fines, *fine)
	}
	return fines, total, rows.Err()
}

// FineByID returns a fine with its user and loan, or sql.ErrNoRows.
func (s *Store) FineByID(ctx context.Context, id int64) (*models.Fine, error) {
	row := s.db.QueryRowContext(ctx, fineSelect+` WHERE f.id = ?`, id)
	return scanFine(row)
}

// PayFine marks a fine as settled and returns it.
func (s *Store) PayFine(ctx context.Context, id int64) (*models.Fine, error) {
	now := timeutil.NowString()
	if _, err := s.db.ExecContext(ctx,
		`UPDATE fines SET paid = 1, paid_at = ?, updated_at = ? WHERE id = ?`,
		now, now, id,
	); err != nil {
		return nil, err
	}
	return s.FineByID(ctx, id)
}

// SumUnpaidFines totals all outstanding fines.
func (s *Store) SumUnpaidFines(ctx context.Context) (int, error) {
	var total sql.NullInt64
	if err := s.db.QueryRowContext(ctx, `SELECT SUM(amount) FROM fines WHERE paid = 0`).Scan(&total); err != nil {
		return 0, err
	}
	return int(total.Int64), nil
}

// SumPaidFines totals all settled fines.
func (s *Store) SumPaidFines(ctx context.Context) (int, error) {
	var total sql.NullInt64
	if err := s.db.QueryRowContext(ctx, `SELECT SUM(amount) FROM fines WHERE paid = 1`).Scan(&total); err != nil {
		return 0, err
	}
	return int(total.Int64), nil
}

// CountUnpaidFines counts outstanding fines.
func (s *Store) CountUnpaidFines(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM fines WHERE paid = 0`).Scan(&n)
	return n, err
}

// SumUnpaidFinesForUser totals a user's outstanding fines.
func (s *Store) SumUnpaidFinesForUser(ctx context.Context, userID int64) (int, error) {
	var total sql.NullInt64
	if err := s.db.QueryRowContext(ctx,
		`SELECT SUM(amount) FROM fines WHERE paid = 0 AND user_id = ?`, userID).Scan(&total); err != nil {
		return 0, err
	}
	return int(total.Int64), nil
}
