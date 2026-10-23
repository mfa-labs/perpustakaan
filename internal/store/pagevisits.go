package store

import (
	"context"

	"perpus/internal/models"
	"perpus/internal/timeutil"
)

// RecordPageVisit stores a website page view.
func (s *Store) RecordPageVisit(ctx context.Context, path string, ip, userAgent *string, userID *int64) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO page_visits (path, ip_address, user_agent, user_id, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		path, ptrOrNil(ip), ptrOrNil(userAgent), ptrOrNilInt64(userID), timeutil.NowString(),
	)
	return err
}

// CountPageVisitsOn counts page views recorded on a date.
func (s *Store) CountPageVisitsOn(ctx context.Context, date string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM page_visits WHERE date(created_at) = ?`, date).Scan(&n)
	return n, err
}

// CountPageVisits counts every page view.
func (s *Store) CountPageVisits(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM page_visits`).Scan(&n)
	return n, err
}

// DailyPageVisitCounts returns page-view counts for the last n days.
func (s *Store) DailyPageVisitCounts(ctx context.Context, days int) ([]DailyCount, error) {
	from := timeutil.FormatDate(timeutil.Now().AddDate(0, 0, -(days - 1)))
	rows, err := s.db.QueryContext(ctx,
		`SELECT date(created_at), COUNT(*) FROM page_visits WHERE date(created_at) >= ? GROUP BY date(created_at)`,
		from)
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

// CategoryCount is a category with its number of books.
type CategoryCount struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// PopularCategories returns the categories with the most books.
func (s *Store) PopularCategories(ctx context.Context, limit int) ([]CategoryCount, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT c.id, c.name, COUNT(b.id) AS total
		FROM categories c
		LEFT JOIN books b ON b.category_id = c.id
		GROUP BY c.id
		ORDER BY total DESC, c.name ASC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CategoryCount
	for rows.Next() {
		var c CategoryCount
		if err := rows.Scan(&c.ID, &c.Name, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// BookLoanCount is a book with its total number of loans.
type BookLoanCount struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Count  int    `json:"count"`
}

// PopularBooks returns the most-borrowed books.
func (s *Store) PopularBooks(ctx context.Context, limit int) ([]BookLoanCount, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT b.id, b.title, b.author, COUNT(l.id) AS total
		FROM loans l
		JOIN books b ON b.id = l.book_id
		GROUP BY b.id
		ORDER BY total DESC, b.title ASC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []BookLoanCount
	for rows.Next() {
		var b BookLoanCount
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Count); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// RecentBooks returns the most recently added books.
func (s *Store) RecentBooks(ctx context.Context, limit int) ([]models.Book, error) {
	rows, err := s.db.QueryContext(ctx, bookSelect+` ORDER BY b.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		book, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, *book)
	}
	return books, rows.Err()
}

// CountVisitLogsSince counts physical visits on or after a date.
func (s *Store) CountVisitLogsSince(ctx context.Context, date string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM visit_logs WHERE date(entry_time) >= ?`, date).Scan(&n)
	return n, err
}

// DailyVisitCounts returns physical visit counts for the last n days.
func (s *Store) DailyVisitCounts(ctx context.Context, days int) ([]DailyCount, error) {
	from := timeutil.FormatDate(timeutil.Now().AddDate(0, 0, -(days - 1)))
	rows, err := s.db.QueryContext(ctx,
		`SELECT date(entry_time), COUNT(*) FROM visit_logs WHERE date(entry_time) >= ? GROUP BY date(entry_time)`,
		from)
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
