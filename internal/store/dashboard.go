package store

import "context"

// CountUsers returns the number of user accounts.
func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

// CountVisitLogsOn counts physical visits checked in on a given date.
func (s *Store) CountVisitLogsOn(ctx context.Context, date string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM visit_logs WHERE date(entry_time) = ?`, date).Scan(&n)
	return n, err
}

// CountVisitLogs counts every physical visit ever recorded.
func (s *Store) CountVisitLogs(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM visit_logs`).Scan(&n)
	return n, err
}
