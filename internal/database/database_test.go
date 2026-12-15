package database_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	"perpus/internal/config"
	"perpus/internal/database"

	"golang.org/x/crypto/bcrypt"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := database.SeedIfEmpty(db, config.Config{BcryptCost: bcrypt.MinCost}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return db
}

func count(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestMigrateAndSeed(t *testing.T) {
	db := newTestDB(t)

	want := map[string]int{
		"users":          4,
		"categories":     8,
		"books":          6,
		"settings":       16,
		"announcements":  2,
		"literary_works": 6,
		"digital_books":  200,
		"loans":          0,
		"fines":          0,
	}
	for table, n := range want {
		if got := count(t, db, table); got != n {
			t.Errorf("%s: got %d rows, want %d", table, got, n)
		}
	}
}

func TestSeedIsIdempotent(t *testing.T) {
	db := newTestDB(t)
	if err := database.SeedIfEmpty(db, config.Config{BcryptCost: bcrypt.MinCost}); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if got := count(t, db, "users"); got != 4 {
		t.Errorf("users after re-seed: got %d, want 4", got)
	}
	if got := count(t, db, "digital_books"); got != 200 {
		t.Errorf("digital_books after re-seed: got %d, want 200", got)
	}
}

func TestSeededPasswordHashesVerify(t *testing.T) {
	db := newTestDB(t)
	var hash string
	if err := db.QueryRow(`SELECT password FROM users WHERE email = ?`, "admin@perpus.sch.id").Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("password")); err != nil {
		t.Errorf("seeded password does not verify: %v", err)
	}
}

func TestForeignKeysEnforcedWithCascade(t *testing.T) {
	db := newTestDB(t)

	var enabled int
	if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 {
		t.Fatalf("foreign_keys pragma = %d, want 1", enabled)
	}

	res, err := db.Exec(`INSERT INTO categories (name, slug) VALUES ('Uji', 'uji')`)
	if err != nil {
		t.Fatal(err)
	}
	catID, _ := res.LastInsertId()
	if _, err := db.Exec(
		`INSERT INTO books (category_id, title, author, publisher, year, isbn) VALUES (?, 'B', 'A', 'P', 2020, 'x')`,
		catID,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(`DELETE FROM categories WHERE id = ?`, catID); err != nil {
		t.Fatal(err)
	}
	var books int
	if err := db.QueryRow(`SELECT COUNT(*) FROM books WHERE category_id = ?`, catID).Scan(&books); err != nil {
		t.Fatal(err)
	}
	if books != 0 {
		t.Errorf("expected cascade delete, %d books remain", books)
	}

	if _, err := db.Exec(
		`INSERT INTO books (category_id, title, author, publisher, year, isbn) VALUES (99999, 'B', 'A', 'P', 2020, 'y')`,
	); err == nil {
		t.Error("expected foreign key violation for missing category")
	}
}

func TestCheckConstraintRejectsBadRole(t *testing.T) {
	db := newTestDB(t)
	if _, err := db.Exec(
		`INSERT INTO users (role, name, email, password) VALUES ('guru', 'X', 'x@y.z', 'p')`,
	); err == nil {
		t.Error("expected CHECK constraint to reject role 'guru'")
	}
}

func TestBooksWithoutISBNAreAllowed(t *testing.T) {
	db := newTestDB(t)

	res, err := db.Exec(`INSERT INTO categories (name, slug) VALUES ('Uji', 'uji')`)
	if err != nil {
		t.Fatal(err)
	}
	catID, _ := res.LastInsertId()

	insert := func(title, isbn string) error {
		_, err := db.Exec(
			`INSERT INTO books (category_id, title, author, publisher, year, isbn) VALUES (?, ?, 'A', 'P', 2020, ?)`,
			catID, title, isbn,
		)
		return err
	}

	if err := insert("Tanpa ISBN 1", ""); err != nil {
		t.Fatalf("first book without isbn: %v", err)
	}
	if err := insert("Tanpa ISBN 2", ""); err != nil {
		t.Fatalf("second book without isbn should be allowed: %v", err)
	}
	if err := insert("ISBN Asli", "978-000-0000-00-1"); err != nil {
		t.Fatalf("book with isbn: %v", err)
	}
	if err := insert("ISBN Duplikat", "978-000-0000-00-1"); err == nil {
		t.Error("expected duplicate non-empty isbn to be rejected")
	}
}
