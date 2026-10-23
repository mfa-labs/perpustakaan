package store

import (
	"context"
	"database/sql"
	"strings"

	"perpus/internal/timeutil"
)

// FineStats summarizes fines.
type FineStats struct {
	TotalUnpaid int `json:"total_unpaid"`
	TotalPaid   int `json:"total_paid"`
	CountUnpaid int `json:"count_unpaid"`
}

// FineReportStats returns fine totals.
func (s *Store) FineReportStats(ctx context.Context) (FineStats, error) {
	var stats FineStats
	if err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(CASE WHEN paid = 0 THEN amount END), 0),
		       COALESCE(SUM(CASE WHEN paid = 1 THEN amount END), 0),
		       COALESCE(SUM(CASE WHEN paid = 0 THEN 1 ELSE 0 END), 0)
		FROM fines`).Scan(&stats.TotalUnpaid, &stats.TotalPaid, &stats.CountUnpaid); err != nil {
		return stats, err
	}
	return stats, nil
}

// InventoryStats summarizes the catalogue.
type InventoryStats struct {
	Total       int `json:"total"`
	TotalCopies int `json:"total_copies"`
	Available   int `json:"available"`
	Empty       int `json:"empty"`
}

// InventoryReportStats returns catalogue totals.
func (s *Store) InventoryReportStats(ctx context.Context) (InventoryStats, error) {
	var stats InventoryStats
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*),
		       COALESCE(SUM(stock), 0),
		       COALESCE(SUM(CASE WHEN stock > 0 THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN stock = 0 THEN 1 ELSE 0 END), 0)
		FROM books`).Scan(&stats.Total, &stats.TotalCopies, &stats.Available, &stats.Empty); err != nil {
		return stats, err
	}
	return stats, nil
}

// ReturnStats summarizes returns.
type ReturnStats struct {
	Total     int `json:"total"`
	ThisMonth int `json:"this_month"`
}

// ReturnReportStats returns return totals within an optional date range.
func (s *Store) ReturnReportStats(ctx context.Context, from, to string) (ReturnStats, error) {
	where, args := dateRange("l.return_date", from, to)
	where = strings.Replace(where, " WHERE ", " WHERE l.status = 'returned' AND ", 1)
	if where == "" {
		where = " WHERE l.status = 'returned'"
	}

	var stats ReturnStats
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM loans l`+where, args...).Scan(&stats.Total); err != nil {
		return stats, err
	}

	month := timeutil.Now().Format("2006-01")
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM loans WHERE status = 'returned' AND substr(return_date, 1, 7) = ?`, month,
	).Scan(&stats.ThisMonth); err != nil {
		return stats, err
	}
	return stats, nil
}

// LoanReportStats summarizes active loans.
type LoanReportStats struct {
	Total   int `json:"total"`
	Overdue int `json:"overdue"`
}

// LoanReportStats returns active and overdue counts within a date range.
func (s *Store) LoanReportStats(ctx context.Context, from, to string) (LoanReportStats, error) {
	where, args := dateRange("l.loan_date", from, to)
	if where == "" {
		where = " WHERE l.status = 'active'"
	} else {
		where = strings.Replace(where, " WHERE ", " WHERE l.status = 'active' AND ", 1)
	}

	var stats LoanReportStats
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM loans l`+where, args...).Scan(&stats.Total); err != nil {
		return stats, err
	}

	overdueWhere, overdueArgs := dateRange("l.loan_date", from, to)
	if overdueWhere == "" {
		overdueWhere = " WHERE l.status = 'active' AND l.due_date < ?"
		overdueArgs = []any{timeutil.Today()}
	} else {
		overdueWhere = strings.Replace(overdueWhere, " WHERE ",
			" WHERE l.status = 'active' AND l.due_date < ? AND ", 1)
		overdueArgs = append([]any{timeutil.Today()}, overdueArgs...)
	}
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM loans l`+overdueWhere, overdueArgs...).Scan(&stats.Overdue); err != nil {
		return stats, err
	}
	return stats, nil
}

// dateRange builds a WHERE clause for an inclusive date column range.
func dateRange(column, from, to string) (string, []any) {
	var (
		clauses []string
		args    []any
	)
	if from != "" {
		clauses = append(clauses, column+" >= ?")
		args = append(args, from)
	}
	if to != "" {
		clauses = append(clauses, column+" <= ?")
		args = append(args, to)
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// LoanHistoryFilter narrows a loan-history report.
type LoanHistoryFilter struct {
	Search   string
	DateFrom string
	DateTo   string
}

func (f LoanHistoryFilter) where() (string, []any) {
	var (
		clauses []string
		args    []any
	)
	if f.Search != "" {
		like := "%" + f.Search + "%"
		clauses = append(clauses, "(u.name LIKE ? OR u.nisn LIKE ? OR b.title LIKE ?)")
		args = append(args, like, like, like)
	}
	if f.DateFrom != "" {
		clauses = append(clauses, "l.loan_date >= ?")
		args = append(args, f.DateFrom)
	}
	if f.DateTo != "" {
		clauses = append(clauses, "l.loan_date <= ?")
		args = append(args, f.DateTo)
	}
	if len(clauses) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

// LoanHistoryStats summarizes a loan-history range.
type LoanHistoryStats struct {
	Total    int `json:"total"`
	Active   int `json:"active"`
	Returned int `json:"returned"`
	Overdue  int `json:"overdue"`
}

// LoanHistorySummary returns the stat cards for a loan-history range.
func (s *Store) LoanHistorySummary(ctx context.Context, f LoanHistoryFilter) (LoanHistoryStats, error) {
	where, args := f.where()
	var stats LoanHistoryStats
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*),
		       COALESCE(SUM(CASE WHEN l.status = 'active' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN l.status = 'returned' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN l.status = 'active' AND l.due_date < ? THEN 1 ELSE 0 END), 0)
		FROM loans l
		JOIN users u ON u.id = l.user_id
		JOIN books b ON b.id = l.book_id`+where,
		append([]any{timeutil.Today()}, args...)...,
	).Scan(&stats.Total, &stats.Active, &stats.Returned, &stats.Overdue); err != nil {
		return stats, err
	}
	return stats, nil
}

// BookLoanGroup aggregates loans per book.
type BookLoanGroup struct {
	BookID   int64  `json:"book_id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Total    int    `json:"total"`
	Active   int    `json:"active"`
	Returned int    `json:"returned"`
	Overdue  int    `json:"overdue"`
}

// GroupLoansByBook aggregates loans by book.
func (s *Store) GroupLoansByBook(ctx context.Context, f LoanHistoryFilter) ([]BookLoanGroup, error) {
	where, args := f.where()
	rows, err := s.db.QueryContext(ctx, `
		SELECT b.id, b.title, c.name,
		       COUNT(*),
		       COALESCE(SUM(CASE WHEN l.status = 'active' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN l.status = 'returned' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN l.status = 'active' AND l.due_date < ? THEN 1 ELSE 0 END), 0)
		FROM loans l
		JOIN users u ON u.id = l.user_id
		JOIN books b ON b.id = l.book_id
		JOIN categories c ON c.id = b.category_id`+where+`
		GROUP BY b.id ORDER BY COUNT(*) DESC, b.title ASC`,
		append([]any{timeutil.Today()}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []BookLoanGroup
	for rows.Next() {
		var g BookLoanGroup
		if err := rows.Scan(&g.BookID, &g.Title, &g.Category, &g.Total, &g.Active, &g.Returned, &g.Overdue); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}

// DayLoanGroup aggregates loans per day.
type DayLoanGroup struct {
	Date     string `json:"date"`
	Total    int    `json:"total"`
	Returned int    `json:"returned"`
	Overdue  int    `json:"overdue"`
}

// GroupLoansByDay aggregates loans by loan date.
func (s *Store) GroupLoansByDay(ctx context.Context, f LoanHistoryFilter) ([]DayLoanGroup, error) {
	where, args := f.where()
	rows, err := s.db.QueryContext(ctx, `
		SELECT l.loan_date,
		       COUNT(*),
		       COALESCE(SUM(CASE WHEN l.status = 'returned' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN l.status = 'active' AND l.due_date < ? THEN 1 ELSE 0 END), 0)
		FROM loans l
		JOIN users u ON u.id = l.user_id
		JOIN books b ON b.id = l.book_id`+where+`
		GROUP BY l.loan_date ORDER BY l.loan_date DESC`,
		append([]any{timeutil.Today()}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []DayLoanGroup
	for rows.Next() {
		var g DayLoanGroup
		if err := rows.Scan(&g.Date, &g.Total, &g.Returned, &g.Overdue); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}

// UserLoanGroup aggregates loans per student.
type UserLoanGroup struct {
	UserID   int64   `json:"user_id"`
	Name     string  `json:"name"`
	NISN     *string `json:"nisn"`
	Total    int     `json:"total"`
	Active   int     `json:"active"`
	Returned int     `json:"returned"`
	Overdue  int     `json:"overdue"`
}

// GroupLoansByUser aggregates loans by student.
func (s *Store) GroupLoansByUser(ctx context.Context, f LoanHistoryFilter) ([]UserLoanGroup, error) {
	where, args := f.where()
	rows, err := s.db.QueryContext(ctx, `
		SELECT u.id, u.name, u.nisn,
		       COUNT(*),
		       COALESCE(SUM(CASE WHEN l.status = 'active' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN l.status = 'returned' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN l.status = 'active' AND l.due_date < ? THEN 1 ELSE 0 END), 0)
		FROM loans l
		JOIN users u ON u.id = l.user_id
		JOIN books b ON b.id = l.book_id`+where+`
		GROUP BY u.id ORDER BY COUNT(*) DESC, u.name ASC`,
		append([]any{timeutil.Today()}, args...)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []UserLoanGroup
	for rows.Next() {
		var (
			g    UserLoanGroup
			nisn sql.NullString
		)
		if err := rows.Scan(&g.UserID, &g.Name, &nisn, &g.Total, &g.Active, &g.Returned, &g.Overdue); err != nil {
			return nil, err
		}
		g.NISN = nullString(nisn)
		groups = append(groups, g)
	}
	return groups, rows.Err()
}
