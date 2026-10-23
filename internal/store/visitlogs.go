package store

import (
	"context"
	"database/sql"

	"perpus/internal/models"
	"perpus/internal/timeutil"
)

const visitLogColumns = `
id, name, identity_number, institution, nisn, entry_time, exit_time, keterangan, created_at, updated_at`

func scanVisitLog(sc rowScanner) (*models.VisitLog, error) {
	var (
		v              models.VisitLog
		identityNumber sql.NullString
		institution    sql.NullString
		nisn           sql.NullString
		exitTime       sql.NullString
		keterangan     sql.NullString
	)
	if err := sc.Scan(
		&v.ID, &v.Name, &identityNumber, &institution, &nisn, &v.EntryTime, &exitTime,
		&keterangan, &v.CreatedAt, &v.UpdatedAt,
	); err != nil {
		return nil, err
	}
	v.IdentityNumber = nullString(identityNumber)
	v.Institution = nullString(institution)
	v.NISN = nullString(nisn)
	v.ExitTime = nullString(exitTime)
	v.Keterangan = nullString(keterangan)
	return &v, nil
}

// VisitLogFilter narrows a visit-log listing.
type VisitLogFilter struct {
	Search string
	Limit  int
	Offset int
}

// ListVisitLogs returns a page of visit logs and the total.
func (s *Store) ListVisitLogs(ctx context.Context, f VisitLogFilter) ([]models.VisitLog, int, error) {
	where := ""
	var args []any
	if f.Search != "" {
		where = " WHERE name LIKE ? OR nisn LIKE ? OR institution LIKE ?"
		like := "%" + f.Search + "%"
		args = append(args, like, like, like)
	}

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM visit_logs`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT `+visitLogColumns+` FROM visit_logs`+where+` ORDER BY id DESC LIMIT ? OFFSET ?`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []models.VisitLog
	for rows.Next() {
		visit, err := scanVisitLog(rows)
		if err != nil {
			return nil, 0, err
		}
		logs = append(logs, *visit)
	}
	return logs, total, rows.Err()
}

// VisitLogByID returns a visit log, or sql.ErrNoRows.
func (s *Store) VisitLogByID(ctx context.Context, id int64) (*models.VisitLog, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+visitLogColumns+` FROM visit_logs WHERE id = ?`, id)
	return scanVisitLog(row)
}

// VisitLogParams are the fields captured at check-in.
type VisitLogParams struct {
	Name           string
	IdentityNumber *string
	Institution    *string
	NISN           *string
	Keterangan     *string
}

// CheckIn creates a visit log with the current time as entry time.
func (s *Store) CheckIn(ctx context.Context, p VisitLogParams) (*models.VisitLog, error) {
	now := timeutil.NowString()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO visit_logs (name, identity_number, institution, nisn, entry_time, keterangan, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		p.Name, ptrOrNil(p.IdentityNumber), ptrOrNil(p.Institution), ptrOrNil(p.NISN),
		now, ptrOrNil(p.Keterangan), now, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.VisitLogByID(ctx, id)
}

// CheckOut records a visit log's exit time.
func (s *Store) CheckOut(ctx context.Context, id int64) (*models.VisitLog, error) {
	now := timeutil.NowString()
	if _, err := s.db.ExecContext(ctx,
		`UPDATE visit_logs SET exit_time = ?, updated_at = ? WHERE id = ?`, now, now, id); err != nil {
		return nil, err
	}
	return s.VisitLogByID(ctx, id)
}

// DailyVisitStat aggregates one day of visits.
type DailyVisitStat struct {
	Date        string `json:"date"`
	CheckIn     int    `json:"check_in"`
	CheckOut    int    `json:"check_out"`
	AvgDuration int    `json:"avg_duration"`
}

// DailyVisitStats returns per-day visit aggregates covering every day in the
// inclusive [from, to] range.
func (s *Store) DailyVisitStats(ctx context.Context, from, to string) ([]DailyVisitStat, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT date(entry_time) AS day,
		       COUNT(*),
		       SUM(CASE WHEN exit_time IS NOT NULL THEN 1 ELSE 0 END),
		       COALESCE(AVG(CASE WHEN exit_time IS NOT NULL
		                         THEN (julianday(exit_time) - julianday(entry_time)) * 1440 END), 0)
		FROM visit_logs
		WHERE date(entry_time) >= ? AND date(entry_time) <= ?
		GROUP BY day`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type agg struct {
		checkIn  int
		checkOut int
		avg      float64
	}
	byDate := map[string]agg{}
	for rows.Next() {
		var (
			day string
			a   agg
		)
		if err := rows.Scan(&day, &a.checkIn, &a.checkOut, &a.avg); err != nil {
			return nil, err
		}
		byDate[day] = a
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	start, err := timeutil.ParseDate(from)
	if err != nil {
		return nil, err
	}
	end, err := timeutil.ParseDate(to)
	if err != nil {
		return nil, err
	}

	out := []DailyVisitStat{}
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		key := timeutil.FormatDate(day)
		a := byDate[key]
		out = append(out, DailyVisitStat{
			Date:        key,
			CheckIn:     a.checkIn,
			CheckOut:    a.checkOut,
			AvgDuration: int(a.avg + 0.5),
		})
	}
	return out, nil
}

// VisitReportTotals summarizes a visit range.
type VisitReportTotals struct {
	TotalCheckIn  int `json:"total_check_in"`
	TotalCheckOut int `json:"total_check_out"`
	AvgDuration   int `json:"avg_duration"`
}

// VisitStats aggregates a visit range into totals.
func (s *Store) VisitStats(ctx context.Context, from, to string) (VisitReportTotals, error) {
	var (
		totals   VisitReportTotals
		checkOut sql.NullInt64
		avg      sql.NullFloat64
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*),
		       SUM(CASE WHEN exit_time IS NOT NULL THEN 1 ELSE 0 END),
		       COALESCE(AVG(CASE WHEN exit_time IS NOT NULL
		                         THEN (julianday(exit_time) - julianday(entry_time)) * 1440 END), 0)
		FROM visit_logs
		WHERE date(entry_time) >= ? AND date(entry_time) <= ?`, from, to,
	).Scan(&totals.TotalCheckIn, &checkOut, &avg)
	if err != nil {
		return totals, err
	}
	totals.TotalCheckOut = int(checkOut.Int64)
	totals.AvgDuration = int(avg.Float64 + 0.5)
	return totals, nil
}
