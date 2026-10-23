package database

import (
	"database/sql"
	"fmt"
	"time"
)

// migration is a single versioned schema change. Migrations are applied in
// slice order and recorded in schema_migrations so re-running is a no-op.
type migration struct {
	name string
	sql  string
}

var migrations = []migration{
	{
		name: "0001_init",
		sql: `
CREATE TABLE users (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    nisn              TEXT UNIQUE,
    role              TEXT NOT NULL DEFAULT 'siswa'
                          CHECK (role IN ('siswa','pustakawan','admin')),
    name              TEXT NOT NULL,
    email             TEXT NOT NULL UNIQUE,
    email_verified_at TEXT,
    password          TEXT NOT NULL,
    remember_token    TEXT,
    created_at        TEXT,
    updated_at        TEXT
);

CREATE TABLE categories (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL,
    slug        TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at  TEXT,
    updated_at  TEXT
);

CREATE TABLE books (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    author      TEXT NOT NULL,
    publisher   TEXT NOT NULL,
    year        INTEGER NOT NULL,
    isbn        TEXT NOT NULL UNIQUE,
    edition     TEXT,
    language    TEXT NOT NULL DEFAULT 'Indonesia',
    page_count  INTEGER,
    cover_image TEXT,
    synopsis    TEXT,
    stock       INTEGER NOT NULL DEFAULT 1,
    created_at  TEXT,
    updated_at  TEXT
);
CREATE INDEX idx_books_category ON books(category_id);

CREATE TABLE loans (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id         INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    loan_date       TEXT NOT NULL,
    due_date        TEXT NOT NULL,
    return_date     TEXT,
    extension_count INTEGER NOT NULL DEFAULT 0,
    status          TEXT NOT NULL DEFAULT 'active'
                       CHECK (status IN ('active','returned','overdue')),
    created_at      TEXT,
    updated_at      TEXT
);
CREATE INDEX idx_loans_user ON loans(user_id);
CREATE INDEX idx_loans_book ON loans(book_id);
CREATE INDEX idx_loans_status ON loans(status);

CREATE TABLE fines (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    loan_id    INTEGER NOT NULL REFERENCES loans(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount     INTEGER NOT NULL,
    paid       INTEGER NOT NULL DEFAULT 0,
    paid_at    TEXT,
    created_at TEXT,
    updated_at TEXT
);
CREATE INDEX idx_fines_user ON fines(user_id);
CREATE INDEX idx_fines_loan ON fines(loan_id);

CREATE TABLE guest_books (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    name         TEXT NOT NULL,
    school_class TEXT,
    visit_type   TEXT NOT NULL
                    CHECK (visit_type IN ('saran','kritik','testimonial')),
    message      TEXT NOT NULL,
    is_approved  INTEGER NOT NULL DEFAULT 0,
    created_at   TEXT,
    updated_at   TEXT
);

CREATE TABLE settings (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    key        TEXT NOT NULL UNIQUE,
    value      TEXT NOT NULL,
    created_at TEXT,
    updated_at TEXT
);

CREATE TABLE visit_logs (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    name            TEXT NOT NULL,
    identity_number TEXT,
    institution     TEXT,
    nisn            TEXT,
    entry_time      TEXT NOT NULL,
    exit_time       TEXT,
    keterangan      TEXT,
    created_at      TEXT,
    updated_at      TEXT
);

CREATE TABLE literary_works (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    title        TEXT NOT NULL,
    author_name  TEXT NOT NULL,
    author_class TEXT,
    category     TEXT NOT NULL
                    CHECK (category IN ('cerpen','puisi','esai','review_buku','artikel','lainnya')),
    content      TEXT NOT NULL,
    excerpt      TEXT,
    is_approved  INTEGER NOT NULL DEFAULT 0,
    is_featured  INTEGER NOT NULL DEFAULT 0,
    published_at TEXT,
    created_at   TEXT,
    updated_at   TEXT
);

CREATE TABLE page_visits (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    path       TEXT NOT NULL,
    ip_address TEXT,
    user_agent TEXT,
    user_id    INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at TEXT NOT NULL
);
CREATE INDEX idx_page_visits_created ON page_visits(created_at);

CREATE TABLE announcements (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    title        TEXT NOT NULL,
    content      TEXT NOT NULL,
    is_published INTEGER NOT NULL DEFAULT 0,
    published_at TEXT,
    created_at   TEXT,
    updated_at   TEXT
);

CREATE TABLE auth_tokens (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash   TEXT NOT NULL UNIQUE,
    remember     INTEGER NOT NULL DEFAULT 0,
    last_used_at TEXT,
    expires_at   TEXT NOT NULL,
    created_at   TEXT
);
CREATE INDEX idx_auth_tokens_user ON auth_tokens(user_id);
`,
	},
}

// Migrate applies every pending migration inside a transaction per migration.
func Migrate(db *sql.DB) error {
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS schema_migrations (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    migration  TEXT NOT NULL UNIQUE,
    applied_at TEXT NOT NULL
)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	applied := map[string]bool{}
	rows, err := db.Query(`SELECT migration FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("read schema_migrations: %w", err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return err
		}
		applied[name] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, m := range migrations {
		if applied[m.name] {
			continue
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(m.sql); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply %s: %w", m.name, err)
		}
		if _, err := tx.Exec(
			`INSERT INTO schema_migrations (migration, applied_at) VALUES (?, ?)`,
			m.name, time.Now().UTC().Format(time.RFC3339),
		); err != nil {
			tx.Rollback()
			return fmt.Errorf("record %s: %w", m.name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit %s: %w", m.name, err)
		}
	}
	return nil
}
