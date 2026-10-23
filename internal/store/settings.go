package store

import (
	"context"
	"database/sql"
	"strconv"

	"perpus/internal/timeutil"
)

// queryer is the subset of *sql.DB / *sql.Tx used by helpers that need to run
// both inside and outside a transaction.
type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// SettingValue returns a setting's value or the fallback when unset.
func (s *Store) SettingValue(ctx context.Context, key, fallback string) (string, error) {
	return settingValue(ctx, s.db, key, fallback)
}

// SettingInt returns a setting parsed as an integer or the fallback.
func (s *Store) SettingInt(ctx context.Context, key string, fallback int) (int, error) {
	return settingInt(ctx, s.db, key, fallback)
}

func settingValue(ctx context.Context, q queryer, key, fallback string) (string, error) {
	var value string
	err := q.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return fallback, nil
	}
	if err != nil {
		return fallback, err
	}
	return value, nil
}

func settingInt(ctx context.Context, q queryer, key string, fallback int) (int, error) {
	raw, err := settingValue(ctx, q, key, "")
	if err != nil {
		return fallback, err
	}
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback, nil
	}
	return n, nil
}

// Settings returns every setting as a key/value map.
func (s *Store) Settings(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		out[key] = value
	}
	return out, rows.Err()
}

// SetSetting upserts a single setting.
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO settings (key, value, created_at, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, timeutil.NowString(), timeutil.NowString(),
	)
	return err
}

// SetSettings upserts several settings in one transaction.
func (s *Store) SetSettings(ctx context.Context, values map[string]string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := timeutil.NowString()
	for key, value := range values {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO settings (key, value, created_at, updated_at)
			VALUES (?, ?, ?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			key, value, now, now,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}
