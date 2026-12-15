package database

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"perpus/internal/config"
	"perpus/internal/timeutil"

	"golang.org/x/crypto/bcrypt"
)

// SeedIfEmpty populates the database with the default dataset only when it has
// no users yet, so it is safe to call on every startup.
func SeedIfEmpty(db *sql.DB, cfg config.Config) error {
	// The digital book directory is reference data, so it is topped up on every
	// startup even when the rest of the dataset is already present.
	if err := seedDigitalBookLinks(db); err != nil {
		return err
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		return nil
	}
	return seed(db, cfg)
}

// seedDigitalBookLinks inserts any missing ebook link entries idempotently.
func seedDigitalBookLinks(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := timeutil.NowString()
	for _, d := range seedDigitalBooks {
		if _, err := tx.Exec(
			`INSERT INTO digital_books
			   (title, author, directory, description, file_name, file_path, file_size,
			    mime_type, url, uploaded_by, created_at, updated_at)
			 SELECT ?, ?, ?, ?, '', '', 0, '', ?, NULL, ?, ?
			 WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = ?)`,
			d.Title, d.Author, d.Directory, d.Description, d.URL, now, now, d.URL,
		); err != nil {
			return fmt.Errorf("seed digital book %s: %w", d.Title, err)
		}
	}
	return tx.Commit()
}

func seed(db *sql.DB, cfg config.Config) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := timeutil.NowString()
	hash := func(pw string) (string, error) {
		b, err := bcrypt.GenerateFromPassword([]byte(pw), cfg.BcryptCost)
		return string(b), err
	}
	exec := func(query string, args ...any) (sql.Result, error) {
		return tx.Exec(query, args...)
	}

	// Users.
	users := []struct {
		nisn  string
		name  string
		email string
		role  string
	}{
		{"", "Admin Utama", "admin@perpus.sch.id", "admin"},
		{"", "Pustakawan Satu", "pustakawan@perpus.sch.id", "pustakawan"},
		{"0081234001", "Ahmad Fadhil", "ahmad@siswa.sch.id", "siswa"},
		{"0081234002", "Siti Nurhaliza", "siti@siswa.sch.id", "siswa"},
	}
	userID := map[string]int64{}
	for _, u := range users {
		pw, err := hash("password")
		if err != nil {
			return err
		}
		res, err := exec(
			`INSERT INTO users (nisn, role, name, email, password, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			nullStr(u.nisn), u.role, u.name, u.email, pw, now, now,
		)
		if err != nil {
			return fmt.Errorf("seed user %s: %w", u.email, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		userID[u.nisn] = id
	}

	// Categories.
	categories := []struct{ name, slug, description string }{
		{"Fiksi", "fiksi", "Novel, cerpen, dan karya fiksi lainnya"},
		{"Non-Fiksi", "non-fiksi", "Buku informatif dan edukatif"},
		{"Sains", "sains", "Buku sains dan teknologi"},
		{"Sejarah", "sejarah", "Buku sejarah dan biografi"},
		{"Matematika", "matematika", "Buku pelajaran matematika"},
		{"Bahasa", "bahasa", "Buku bahasa Indonesia dan asing"},
		{"Agama", "agama", "Buku keagamaan"},
		{"Seni", "seni", "Buku seni dan budaya"},
	}
	catID := map[string]int64{}
	for _, c := range categories {
		res, err := exec(
			`INSERT INTO categories (name, slug, description, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?)`,
			c.name, c.slug, c.description, now, now,
		)
		if err != nil {
			return fmt.Errorf("seed category %s: %w", c.slug, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		catID[c.slug] = id
	}

	// Books.
	books := []struct {
		slug, title, author, publisher, isbn, synopsis string
		year, stock                                    int
	}{
		{"fiksi", "Laskar Pelangi", "Andrea Hirata", "Bentang Pustaka", "978-979-3062-79-2", "Kisah perjuangan belajar anak-anak di Belitong", 2005, 3},
		{"fiksi", "Bumi Manusia", "Pramoedya Ananta Toer", "Gramedia", "978-602-291-100-1", "Roman pertama tetralogi Buru", 1980, 2},
		{"non-fiksi", "Bumi", "Tere Liye", "Gramedia", "978-602-03-0680-4", "Petualangan Raib dan kawan-kawan ke dimensi lain", 2014, 4},
		{"sains", "Kamus Sains", "Tim Literasi", "Erlangga", "978-602-290-123-4", "Kamus istilah sains lengkap untuk siswa SMP", 2018, 5},
		{"sejarah", "Sejarah Nusantara", "Tim Historia", "BIP", "978-602-291-567-8", "Ringkasan sejarah Indonesia dari kerajaan hingga kemerdekaan", 2020, 2},
		{"matematika", "Matematika Kelas VII", "Yulianti", "Erlangga", "978-602-290-789-0", "Buku pelajaran matematika kelas 7 SMP Kurikulum Merdeka", 2021, 6},
	}
	for _, b := range books {
		if _, err := exec(
			`INSERT INTO books (category_id, title, author, publisher, year, isbn, synopsis, stock, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			catID[b.slug], b.title, b.author, b.publisher, b.year, b.isbn, b.synopsis, b.stock, now, now,
		); err != nil {
			return fmt.Errorf("seed book %s: %w", b.isbn, err)
		}
	}

	// Settings.
	faqJSON, err := json.Marshal(seedFAQs)
	if err != nil {
		return err
	}
	settings := [][2]string{
		{"max_borrow", "3"},
		{"loan_days", "7"},
		{"fine_per_day", "500"},
		{"max_extension", "1"},
		{"school_name", "SMP Negeri 1 Jakarta"},
		{"library_name", "Perpustakaan Pustaka Jaya"},
		{"address", "Jl. Pendidikan No. 123, Jakarta Selatan"},
		{"phone", "(021) 1234-5678"},
		{"email", "perpustakaan@smpn1jakarta.sch.id"},
		{"opening_hours_weekday", "07.00 - 15.00"},
		{"opening_hours_saturday", "07.00 - 12.00"},
		{"sop_content", sopContent},
		{"about_content", aboutContent},
		{"faq_content", string(faqJSON)},
	}
	for _, s := range settings {
		if _, err := exec(
			`INSERT INTO settings (key, value, created_at, updated_at) VALUES (?, ?, ?, ?)`,
			s[0], s[1], now, now,
		); err != nil {
			return fmt.Errorf("seed setting %s: %w", s[0], err)
		}
	}

	// Announcements.
	for _, a := range seedAnnouncements {
		if _, err := exec(
			`INSERT INTO announcements (title, content, is_published, published_at, created_at, updated_at)
			 VALUES (?, ?, 1, ?, ?, ?)`,
			a.Title, a.Content, now, now, now,
		); err != nil {
			return fmt.Errorf("seed announcement %s: %w", a.Title, err)
		}
	}

	// Literary works.
	for _, w := range seedWorks {
		var owner any
		switch w.Owner {
		case 1:
			owner = userID["0081234001"]
		case 2:
			owner = userID["0081234002"]
		default:
			owner = nil
		}
		published := timeutil.Now().AddDate(0, 0, -w.PublishedDaysAgo)
		if _, err := exec(
			`INSERT INTO literary_works
			   (user_id, title, author_name, author_class, category, content, excerpt,
			    is_approved, is_featured, published_at, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			owner, w.Title, w.AuthorName, w.AuthorClass, w.Category, w.Content, w.Excerpt,
			boolInt(w.Approved), boolInt(w.Featured), timeutil.FormatTime(published), now, now,
		); err != nil {
			return fmt.Errorf("seed literary work %s: %w", w.Title, err)
		}
	}

	return tx.Commit()
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
