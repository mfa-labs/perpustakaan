package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"perpus/internal/models"
	"perpus/internal/timeutil"
)

// Business-rule errors returned by the loan operations.
var (
	ErrMaxBorrow       = errors.New("batas peminjaman tercapai")
	ErrBookUnavailable = errors.New("stok buku tidak tersedia")
	ErrAlreadyBorrowed = errors.New("buku sudah dipinjam siswa ini")
	ErrLoanNotActive   = errors.New("peminjaman tidak aktif")
	ErrExtensionLimit  = errors.New("batas perpanjangan tercapai")
	ErrBookQueued      = errors.New("buku sedang dipinjam peminjam lain")
)

const loanSelect = `
SELECT
    l.id, l.user_id, l.book_id, l.loan_date, l.due_date, l.return_date, l.extension_count,
    l.status, l.created_at, l.updated_at,
    u.id, u.nisn, u.role, u.name, u.email, u.email_verified_at, u.password, u.created_at, u.updated_at,
    b.id, b.category_id, b.title, b.author, b.publisher, b.year, b.isbn, b.edition, b.language,
    b.page_count, b.cover_image, b.synopsis, b.stock, b.created_at, b.updated_at,
    b.stock - (SELECT COUNT(*) FROM loans l2 WHERE l2.book_id = b.id AND l2.status = 'active'),
    c.id, c.name, c.slug, c.description, c.created_at, c.updated_at,
    f.id, f.loan_id, f.user_id, f.amount, f.paid, f.paid_at, f.created_at, f.updated_at
FROM loans l
JOIN users u ON u.id = l.user_id
JOIN books b ON b.id = l.book_id
JOIN categories c ON c.id = b.category_id
LEFT JOIN fines f ON f.loan_id = l.id`

func scanLoan(sc rowScanner) (*models.Loan, error) {
	var (
		l          models.Loan
		returnDate sql.NullString
		u          models.User
		nisn       sql.NullString
		verified   sql.NullString
		b          models.Book
		edition    sql.NullString
		pageCount  sql.NullInt64
		coverImage sql.NullString
		synopsis   sql.NullString
		cat        models.Category
		catDesc    sql.NullString
		fID        sql.NullInt64
		fLoanID    sql.NullInt64
		fUserID    sql.NullInt64
		fAmount    sql.NullInt64
		fPaid      sql.NullInt64
		fPaidAt    sql.NullString
		fCreated   sql.NullString
		fUpdated   sql.NullString
	)
	if err := sc.Scan(
		&l.ID, &l.UserID, &l.BookID, &l.LoanDate, &l.DueDate, &returnDate, &l.ExtensionCount,
		&l.Status, &l.CreatedAt, &l.UpdatedAt,
		&u.ID, &nisn, &u.Role, &u.Name, &u.Email, &verified, &u.Password, &u.CreatedAt, &u.UpdatedAt,
		&b.ID, &b.CategoryID, &b.Title, &b.Author, &b.Publisher, &b.Year, &b.ISBN, &edition,
		&b.Language, &pageCount, &coverImage, &synopsis, &b.Stock, &b.CreatedAt, &b.UpdatedAt,
		&b.AvailableStock,
		&cat.ID, &cat.Name, &cat.Slug, &catDesc, &cat.CreatedAt, &cat.UpdatedAt,
		&fID, &fLoanID, &fUserID, &fAmount, &fPaid, &fPaidAt, &fCreated, &fUpdated,
	); err != nil {
		return nil, err
	}

	l.ReturnDate = nullString(returnDate)
	u.NISN = nullString(nisn)
	u.EmailVerifiedAt = nullString(verified)
	b.Edition = nullString(edition)
	b.PageCount = nullInt(pageCount)
	b.CoverImage = nullString(coverImage)
	b.Synopsis = nullString(synopsis)
	cat.Description = derefString(catDesc)
	b.Category = &cat
	l.User = &u
	l.Book = &b

	if fID.Valid {
		fine := &models.Fine{
			ID:        fID.Int64,
			LoanID:    fLoanID.Int64,
			UserID:    fUserID.Int64,
			Amount:    int(fAmount.Int64),
			Paid:      fPaid.Int64 == 1,
			PaidAt:    nullString(fPaidAt),
			CreatedAt: derefString(fCreated),
			UpdatedAt: derefString(fUpdated),
		}
		l.Fine = fine
	}

	l.IsOverdue = l.Status == models.LoanActive && l.DueDate < timeutil.Today()
	if l.IsOverdue {
		l.DaysOverdue = daysBetween(l.DueDate, timeutil.Today())
	}
	return &l, nil
}

func daysBetween(from, to string) int {
	start, err1 := timeutil.ParseDate(from)
	end, err2 := timeutil.ParseDate(to)
	if err1 != nil || err2 != nil {
		return 0
	}
	days := int(end.Sub(start).Hours() / 24)
	if days < 0 {
		days = -days
	}
	return days
}

// LoanFilter narrows a loan listing.
type LoanFilter struct {
	Search string
	// Status is one of active, returned, overdue, or empty for all.
	Status   string
	UserID   int64
	DateFrom string
	DateTo   string
	// ReturnFrom / ReturnTo filter on the return date instead of the loan date.
	ReturnFrom string
	ReturnTo   string
	Limit      int
	Offset     int
}

func (f LoanFilter) where() (string, []any) {
	var (
		clauses []string
		args    []any
	)
	if f.Search != "" {
		like := "%" + f.Search + "%"
		clauses = append(clauses, "(u.name LIKE ? OR u.nisn LIKE ? OR b.title LIKE ?)")
		args = append(args, like, like, like)
	}
	switch f.Status {
	case models.LoanOverdue:
		clauses = append(clauses, "l.status = 'active' AND l.due_date < ?")
		args = append(args, timeutil.Today())
	case models.LoanActive, models.LoanReturned:
		clauses = append(clauses, "l.status = ?")
		args = append(args, f.Status)
	}
	if f.UserID > 0 {
		clauses = append(clauses, "l.user_id = ?")
		args = append(args, f.UserID)
	}
	if f.DateFrom != "" {
		clauses = append(clauses, "l.loan_date >= ?")
		args = append(args, f.DateFrom)
	}
	if f.DateTo != "" {
		clauses = append(clauses, "l.loan_date <= ?")
		args = append(args, f.DateTo)
	}
	if f.ReturnFrom != "" {
		clauses = append(clauses, "l.return_date >= ?")
		args = append(args, f.ReturnFrom)
	}
	if f.ReturnTo != "" {
		clauses = append(clauses, "l.return_date <= ?")
		args = append(args, f.ReturnTo)
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// ListLoans returns a page of loans and the total matching the filter.
func (s *Store) ListLoans(ctx context.Context, f LoanFilter) ([]models.Loan, int, error) {
	where, args := f.where()

	var total int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM loans l
		 JOIN users u ON u.id = l.user_id
		 JOIN books b ON b.id = l.book_id`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx,
		loanSelect+where+` ORDER BY l.id DESC LIMIT ? OFFSET ?`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var loans []models.Loan
	for rows.Next() {
		loan, err := scanLoan(rows)
		if err != nil {
			return nil, 0, err
		}
		loans = append(loans, *loan)
	}
	return loans, total, rows.Err()
}

// LoanByID returns a loan with its user, book and fine, or sql.ErrNoRows.
func (s *Store) LoanByID(ctx context.Context, id int64) (*models.Loan, error) {
	row := s.db.QueryRowContext(ctx, loanSelect+` WHERE l.id = ?`, id)
	return scanLoan(row)
}

// BookUnavailableError names the book that has no copies left. It satisfies
// errors.Is(err, ErrBookUnavailable) so callers can keep switching on the
// sentinel while still surfacing a helpful message.
type BookUnavailableError struct {
	Title string
}

func (e BookUnavailableError) Error() string {
	if e.Title == "" {
		return ErrBookUnavailable.Error()
	}
	return ErrBookUnavailable.Error() + ": " + e.Title
}

func (e BookUnavailableError) Is(target error) bool { return target == ErrBookUnavailable }

// AlreadyBorrowedError names a book the student already holds an active loan
// on, or that was requested twice in the same borrow.
type AlreadyBorrowedError struct {
	Title string
}

func (e AlreadyBorrowedError) Error() string {
	if e.Title == "" {
		return ErrAlreadyBorrowed.Error()
	}
	return ErrAlreadyBorrowed.Error() + ": " + e.Title
}

func (e AlreadyBorrowedError) Is(target error) bool { return target == ErrAlreadyBorrowed }

// CreateLoans borrows one or more books for a student in a single immediate
// transaction, so the borrowing-limit check, the availability checks and every
// insert succeed or fail together. Returns the created loans in requested order.
func (s *Store) CreateLoans(ctx context.Context, siswaID int64, bookIDs []int64) ([]models.Loan, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	maxBorrow, err := settingInt(ctx, tx, "max_borrow", 3)
	if err != nil {
		return nil, err
	}
	loanDays, err := settingInt(ctx, tx, "loan_days", 7)
	if err != nil {
		return nil, err
	}

	var active int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM loans WHERE user_id = ? AND status = 'active'`, siswaID,
	).Scan(&active); err != nil {
		return nil, err
	}
	if active+len(bookIDs) > maxBorrow {
		return nil, ErrMaxBorrow
	}

	// The same book may be requested more than once, so compare the number of
	// copies requested against the copies available rather than only checking
	// for zero.
	requested := map[int64]int{}
	for _, bookID := range bookIDs {
		requested[bookID]++
	}
	for bookID, wanted := range requested {
		var (
			title     string
			available int
		)
		err := tx.QueryRowContext(ctx, `
			SELECT b.title,
			       b.stock - (SELECT COUNT(*) FROM loans l WHERE l.book_id = b.id AND l.status = 'active')
			FROM books b WHERE b.id = ?`, bookID).Scan(&title, &available)
		if err == sql.ErrNoRows {
			return nil, BookUnavailableError{}
		}
		if err != nil {
			return nil, err
		}

		// A student may not hold two active loans of the same book: not a book
		// requested twice in this borrow, and not a copy they still have out.
		if wanted > 1 {
			return nil, AlreadyBorrowedError{Title: title}
		}
		var held int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM loans
			WHERE user_id = ? AND book_id = ? AND status = 'active'`, siswaID, bookID,
		).Scan(&held); err != nil {
			return nil, err
		}
		if held > 0 {
			return nil, AlreadyBorrowedError{Title: title}
		}

		if available < wanted {
			return nil, BookUnavailableError{Title: title}
		}
	}

	today := timeutil.Now()
	now := timeutil.NowString()
	dueDate := timeutil.FormatDate(today.AddDate(0, 0, loanDays))

	ids := make([]int64, 0, len(bookIDs))
	for _, bookID := range bookIDs {
		res, err := tx.ExecContext(ctx, `
			INSERT INTO loans (user_id, book_id, loan_date, due_date, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, 'active', ?, ?)`,
			siswaID, bookID, timeutil.FormatDate(today), dueDate, now, now,
		)
		if err != nil {
			return nil, err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	loans := make([]models.Loan, 0, len(ids))
	for _, id := range ids {
		loan, err := s.LoanByID(ctx, id)
		if err != nil {
			return nil, err
		}
		loans = append(loans, *loan)
	}
	return loans, nil
}

// ReturnLoan marks a loan returned and creates a fine when it is late. Both
// writes happen in one transaction.
func (s *Store) ReturnLoan(ctx context.Context, loanID int64) (*models.Loan, int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()

	var (
		userID  int64
		dueDate string
		status  string
	)
	if err := tx.QueryRowContext(ctx,
		`SELECT user_id, due_date, status FROM loans WHERE id = ?`, loanID,
	).Scan(&userID, &dueDate, &status); err != nil {
		return nil, 0, err
	}
	if status != models.LoanActive {
		return nil, 0, ErrLoanNotActive
	}

	today := timeutil.Today()
	fineAmount := 0
	if today > dueDate {
		finePerDay, err := settingInt(ctx, tx, "fine_per_day", 500)
		if err != nil {
			return nil, 0, err
		}
		fineAmount = daysBetween(dueDate, today) * finePerDay
	}

	now := timeutil.NowString()
	if _, err := tx.ExecContext(ctx,
		`UPDATE loans SET return_date = ?, status = 'returned', updated_at = ? WHERE id = ?`,
		today, now, loanID,
	); err != nil {
		return nil, 0, err
	}
	if fineAmount > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO fines (loan_id, user_id, amount, paid, created_at, updated_at)
			VALUES (?, ?, ?, 0, ?, ?)`,
			loanID, userID, fineAmount, now, now,
		); err != nil {
			return nil, 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}
	loan, err := s.LoanByID(ctx, loanID)
	if err != nil {
		return nil, 0, err
	}
	return loan, fineAmount, nil
}

// ExtendLoan pushes a loan's due date out by the configured loan period.
func (s *Store) ExtendLoan(ctx context.Context, loanID int64) (*models.Loan, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var (
		bookID         int64
		dueDate        string
		status         string
		extensionCount int
	)
	if err := tx.QueryRowContext(ctx,
		`SELECT book_id, due_date, status, extension_count FROM loans WHERE id = ?`, loanID,
	).Scan(&bookID, &dueDate, &status, &extensionCount); err != nil {
		return nil, err
	}
	if status != models.LoanActive {
		return nil, ErrLoanNotActive
	}

	maxExtension, err := settingInt(ctx, tx, "max_extension", 1)
	if err != nil {
		return nil, err
	}
	if extensionCount >= maxExtension {
		return nil, ErrExtensionLimit
	}

	var others int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM loans
		WHERE book_id = ? AND status = 'active' AND id <> ?`, bookID, loanID).Scan(&others); err != nil {
		return nil, err
	}
	if others > 0 {
		return nil, ErrBookQueued
	}

	loanDays, err := settingInt(ctx, tx, "loan_days", 7)
	if err != nil {
		return nil, err
	}
	current, err := timeutil.ParseDate(dueDate)
	if err != nil {
		return nil, err
	}
	newDue := timeutil.FormatDate(current.AddDate(0, 0, loanDays))

	if _, err := tx.ExecContext(ctx,
		`UPDATE loans SET due_date = ?, extension_count = extension_count + 1, updated_at = ? WHERE id = ?`,
		newDue, timeutil.NowString(), loanID,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.LoanByID(ctx, loanID)
}

// CountLoans counts loans matching an optional status ("overdue" is computed).
func (s *Store) CountLoans(ctx context.Context, status string) (int, error) {
	query := `SELECT COUNT(*) FROM loans`
	args := []any{}
	switch status {
	case "":
	case models.LoanOverdue:
		query += ` WHERE status = 'active' AND due_date < ?`
		args = append(args, timeutil.Today())
	default:
		query += ` WHERE status = ?`
		args = append(args, status)
	}
	var n int
	err := s.db.QueryRowContext(ctx, query, args...).Scan(&n)
	return n, err
}

// CountLoansForUser counts every loan belonging to a user.
func (s *Store) CountLoansForUser(ctx context.Context, userID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM loans WHERE user_id = ?`, userID).Scan(&n)
	return n, err
}

// CountLoansSince counts all loans created on or after a date.
func (s *Store) CountLoansSince(ctx context.Context, since string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM loans WHERE loan_date >= ?`, since).Scan(&n)
	return n, err
}

// CountActiveLoansForUser counts a user's outstanding loans.
func (s *Store) CountActiveLoansForUser(ctx context.Context, userID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM loans WHERE user_id = ? AND status = 'active'`, userID).Scan(&n)
	return n, err
}

// RecentLoansForUser returns a user's most recent loans.
func (s *Store) RecentLoansForUser(ctx context.Context, userID int64, limit int) ([]models.Loan, error) {
	rows, err := s.db.QueryContext(ctx,
		loanSelect+` WHERE l.user_id = ? ORDER BY l.id DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var loans []models.Loan
	for rows.Next() {
		loan, err := scanLoan(rows)
		if err != nil {
			return nil, err
		}
		loans = append(loans, *loan)
	}
	return loans, rows.Err()
}

// LoansDueSoonForUser returns active loans due within the given number of days.
func (s *Store) LoansDueSoonForUser(ctx context.Context, userID int64, withinDays int) ([]models.Loan, error) {
	today := timeutil.Now()
	from := timeutil.FormatDate(today)
	to := timeutil.FormatDate(today.AddDate(0, 0, withinDays))
	rows, err := s.db.QueryContext(ctx,
		loanSelect+` WHERE l.user_id = ? AND l.status = 'active' AND l.due_date >= ? AND l.due_date <= ?
		             ORDER BY l.due_date ASC`, userID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var loans []models.Loan
	for rows.Next() {
		loan, err := scanLoan(rows)
		if err != nil {
			return nil, err
		}
		loans = append(loans, *loan)
	}
	return loans, rows.Err()
}

// DailyLoanCounts returns loan counts per day for the last n days, oldest first.
type DailyCount struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

func (s *Store) DailyLoanCounts(ctx context.Context, days int) ([]DailyCount, error) {
	from := timeutil.FormatDate(timeutil.Now().AddDate(0, 0, -(days - 1)))
	rows, err := s.db.QueryContext(ctx,
		`SELECT loan_date, COUNT(*) FROM loans WHERE loan_date >= ? GROUP BY loan_date`, from)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[string]int{}
	for rows.Next() {
		var date string
		var n int
		if err := rows.Scan(&date, &n); err != nil {
			return nil, err
		}
		counts[date] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]DailyCount, 0, days)
	for i := days - 1; i >= 0; i-- {
		date := timeutil.FormatDate(timeutil.Now().AddDate(0, 0, -i))
		out = append(out, DailyCount{Date: date, Count: counts[date]})
	}
	return out, nil
}
