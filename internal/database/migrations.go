package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// migration is a single versioned schema change. Migrations are applied in
// slice order and recorded in schema_migrations so re-running is a no-op.
type migration struct {
	name string
	sql  string
	// rebuild marks a migration that recreates a table referenced by foreign
	// keys. SQLite cannot drop a column-level UNIQUE constraint, so such a
	// migration rebuilds the table; that requires foreign key enforcement to be
	// off, and PRAGMA foreign_keys is a no-op inside a transaction, so these
	// migrations run outside one.
	rebuild bool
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
	{
		// The catalogue keeps many books that carry no ISBN, so uniqueness must
		// only apply to the ISBNs that are actually present. SQLite cannot drop
		// the column-level UNIQUE declared in 0001, so the table is rebuilt with
		// an empty string standing in for "no ISBN" plus a partial unique index.
		name:    "0002_books_isbn_optional",
		rebuild: true,
		sql: `
CREATE TABLE books_new (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    author      TEXT NOT NULL,
    publisher   TEXT NOT NULL,
    year        INTEGER NOT NULL,
    isbn        TEXT NOT NULL DEFAULT '',
    edition     TEXT,
    language    TEXT NOT NULL DEFAULT 'Indonesia',
    page_count  INTEGER,
    cover_image TEXT,
    synopsis    TEXT,
    stock       INTEGER NOT NULL DEFAULT 1,
    created_at  TEXT,
    updated_at  TEXT
);
INSERT INTO books_new (id, category_id, title, author, publisher, year, isbn, edition,
                       language, page_count, cover_image, synopsis, stock, created_at, updated_at)
SELECT id, category_id, title, author, publisher, year, isbn, edition,
       language, page_count, cover_image, synopsis, stock, created_at, updated_at
FROM books;
DROP TABLE books;
ALTER TABLE books_new RENAME TO books;
CREATE INDEX idx_books_category ON books(category_id);
CREATE UNIQUE INDEX idx_books_isbn_unique ON books(isbn) WHERE isbn <> '';
`,
	},
	{
		// SeedIfEmpty only runs on an empty database, so an already populated
		// installation would never receive the organization chart settings. This
		// data migration inserts them for both fresh and existing databases.
		name: "0003_organization_content",
		sql: `
INSERT INTO settings (key, value, created_at, updated_at)
SELECT 'organization_content',
       'Kepala Sekolah | Mufriza, S.Pd
  Pembina | Nurjannah, S.Ag, S.IP, M.IP
  Kepala Perpustakaan | Siti Aisyah, S.Pd
    Pelayanan Teknik | M. Jalil
    Layanan Pemustaka | Arfiah, S.Pd
    TI. Komunikasi | Nuriah, S.Pd
    Pengguna | Dewan Guru dan Siswa',
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM settings WHERE key = 'organization_content');

INSERT INTO settings (key, value, created_at, updated_at)
SELECT 'organization_signature',
       'Krueng Seunong, 13 Juli 2026
Kepala Perpustakaan

Siti Aisyah, S.Pd
NIP 19700818 200801 2 002',
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM settings WHERE key = 'organization_signature');
`,
	},
	{
		name: "0004_digital_books",
		sql: `
CREATE TABLE digital_books (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    title       TEXT NOT NULL,
    author      TEXT NOT NULL,
    directory   TEXT NOT NULL DEFAULT 'Umum',
    description TEXT,
    file_name   TEXT NOT NULL,
    file_path   TEXT NOT NULL,
    file_size   INTEGER NOT NULL DEFAULT 0,
    mime_type   TEXT NOT NULL DEFAULT 'application/pdf',
    uploaded_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at  TEXT,
    updated_at  TEXT
);
CREATE INDEX idx_digital_books_directory ON digital_books(directory);
`,
	},
	{
		// Digital books can also be listed as external links without uploading
		// a file; an empty file_path marks a link entry.
		name: "0005_digital_books_url",
		sql: `
ALTER TABLE digital_books ADD COLUMN url TEXT NOT NULL DEFAULT '';
CREATE INDEX idx_digital_books_url ON digital_books(url);
`,
	},
	{
		// Seed the default SMP ebook directory for existing installations too,
		// since SeedIfEmpty only runs on an empty database.
		name: "0006_digital_books_seed",
		sql: `
INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'SIBI - Sistem Informasi Perbukuan Indonesia', 'Kemendikdasmen',
       'Buku Pelajaran SMP',
       'Buku teks kurikulum resmi SD, SMP, dan SMA yang dapat dibaca dan diunduh gratis.',
       '', '', 0, '', 'https://buku.kemendikdasmen.go.id/', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://buku.kemendikdasmen.go.id/');

INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'Buku Digital Kemendikdasmen', 'Kemendikdasmen',
       'Buku Pelajaran SMP',
       'Koleksi buku digital pendidikan untuk bahan belajar siswa dan guru.',
       '', '', 0, '', 'https://budi.kemendikdasmen.go.id/', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://budi.kemendikdasmen.go.id/');

INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'Koleksi Buku Digital Ditjen SMP', 'Kemendikdasmen',
       'Buku Pelajaran SMP',
       'Koleksi buku digital khusus jenjang SMP.',
       '', '', 0, '', 'https://ditsmp.kemendikdasmen.go.id/buku', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://ditsmp.kemendikdasmen.go.id/buku');

INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'BukuSekolah.id', 'BukuSekolah.id',
       'Buku Pelajaran SMP',
       'Buku sekolah digital, modul belajar, dan latihan soal.',
       '', '', 0, '', 'https://bukusekolah.id/', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://bukusekolah.id/');

INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'Annibuku - Buku Sekolah Elektronik', 'Annibuku',
       'Buku Pelajaran SMP',
       'Agregator lebih dari 4.200 Buku Sekolah Elektronik SD, SMP, SMA, dan SMK.',
       '', '', 0, '', 'https://annibuku.com/bse', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://annibuku.com/bse');

INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'BintangPusnas Edu', 'Perpusnas RI',
       'Perpustakaan Digital',
       'Koleksi buku digital, buku audio, dan video edukasi untuk sekolah dan madrasah.',
       '', '', 0, '', 'https://bintangpusnas.perpusnas.go.id/', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://bintangpusnas.perpusnas.go.id/');

INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'iPusnas', 'Perpusnas RI',
       'Perpustakaan Digital',
       'Perpustakaan digital nasional untuk membaca buku secara gratis dan legal.',
       '', '', 0, '', 'https://ipusnas.id/index.html', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://ipusnas.id/index.html');

INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'Open Library', 'Internet Archive',
       'Perpustakaan Digital',
       'Perpustakaan daring dengan pinjaman buku digital dan koleksi domain publik.',
       '', '', 0, '', 'https://openlibrary.org/', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://openlibrary.org/');

INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'OpenStax K-12 Textbooks', 'OpenStax',
       'Materi Terbuka (OER)',
       'Buku teks K-12 berlisensi terbuka untuk matematika, sains, dan ilmu sosial.',
       '', '', 0, '', 'https://openstax.org/k12', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://openstax.org/k12');

INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'OER Commons - Open Textbooks', 'OER Commons',
       'Materi Terbuka (OER)',
       'Sumber belajar dan buku teks terbuka yang dapat diadaptasi.',
       '', '', 0, '', 'https://oercommons.org/hubs/open-textbooks', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://oercommons.org/hubs/open-textbooks');

INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'Pressbooks Directory', 'Pressbooks',
       'Materi Terbuka (OER)',
       'Direktori ribuan buku open-access dari berbagai organisasi pendidikan.',
       '', '', 0, '', 'https://pressbooks.directory/', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://pressbooks.directory/');

INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT 'Project Gutenberg', 'Project Gutenberg',
       'Sastra Klasik',
       'Buku domain publik gratis, termasuk sastra klasik untuk bacaan siswa.',
       '', '', 0, '', 'https://www.gutenberg.org/', NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
WHERE NOT EXISTS (SELECT 1 FROM digital_books WHERE url = 'https://www.gutenberg.org/');
`,
	},
	{
		name: "0007_digital_books_seed_more",
		sql: `
INSERT INTO digital_books
  (title, author, directory, description, file_name, file_path, file_size,
   mime_type, url, uploaded_by, created_at, updated_at)
SELECT v.title, v.author, v.directory, v.description, '', '', 0, '', v.url, NULL,
       strftime('%Y-%m-%dT%H:%M:%SZ','now'), strftime('%Y-%m-%dT%H:%M:%SZ','now')
FROM (
  SELECT 'Sembari - Koleksi Buku Digital' AS title, 'Kemendikdasmen' AS author, 'Buku Pelajaran SMP' AS directory, 'Ribuan buku digital gratis untuk anak Indonesia, dapat difilter berdasarkan jenjang, kategori, dan lisensi.' AS description, 'https://sembari.kemendikdasmen.go.id/koleksi' AS url
  UNION ALL
  SELECT 'Perpustakaan Kemendikdasmen RI' AS title, 'Kemendikdasmen' AS author, 'Perpustakaan Digital' AS directory, 'Koleksi buku, buku digital, audiovisual, majalah, dan jurnal elektronik pendidikan.' AS description, 'https://perpustakaan.kemendikdasmen.go.id/' AS url
  UNION ALL
  SELECT 'Rumah Pendidikan' AS title, 'Kemendikdasmen' AS author, 'Buku Pelajaran SMP' AS directory, 'Portal layanan pendidikan terintegrasi untuk siswa, guru, dan sekolah.' AS description, 'https://rumah.pendidikan.go.id/' AS url
  UNION ALL
  SELECT 'Sumber Belajar Ruang Murid' AS title, 'Kemendikdasmen' AS author, 'Buku Pelajaran SMP' AS directory, 'Materi pembelajaran sesuai kurikulum dan kebutuhan belajar siswa.' AS description, 'https://murid.kemendikdasmen.go.id/sumber-belajar' AS url
  UNION ALL
  SELECT 'BUDI Pojok Baca' AS title, 'Kemendikdasmen' AS author, 'Bacaan Anak' AS directory, 'Platform berbagi, membaca, dan menerbitkan karya literasi anak Indonesia.' AS description, 'https://budi.kemendikdasmen.go.id/pojokbaca' AS url
  UNION ALL
  SELECT 'Open Textbook Library' AS title, 'University of Minnesota' AS author, 'Materi Terbuka (OER)' AS directory, 'Direktori buku teks terbuka yang dapat digunakan dan diadaptasi secara gratis.' AS description, 'https://open.umn.edu/opentextbooks' AS url
  UNION ALL
  SELECT 'LibreTexts K-12' AS title, 'LibreTexts' AS author, 'Materi Terbuka (OER)' AS directory, 'Perpustakaan buku teks K-12 terbuka untuk berbagai mata pelajaran.' AS description, 'https://k12.libretexts.org/' AS url
  UNION ALL
  SELECT 'CK-12' AS title, 'CK-12 Foundation' AS author, 'Materi Terbuka (OER)' AS directory, 'Buku teks, video, latihan, dan kartu belajar gratis untuk berbagai konsep pelajaran.' AS description, 'https://www.ck12.org/' AS url
  UNION ALL
  SELECT 'Directory of Open Access Books (DOAB)' AS title, 'DOAB Foundation' AS author, 'Materi Terbuka (OER)' AS directory, 'Direktori buku akses terbuka yang ditelaah sejawat.' AS description, 'https://doabooks.org/' AS url
  UNION ALL
  SELECT 'OAPEN' AS title, 'OAPEN Foundation' AS author, 'Materi Terbuka (OER)' AS directory, 'Koleksi buku akses terbuka untuk pendidikan dan riset.' AS description, 'https://www.oapen.org/' AS url
  UNION ALL
  SELECT 'Project Gutenberg - Buku Anak' AS title, 'Project Gutenberg' AS author, 'Sastra Klasik' AS directory, 'Rak khusus sastra anak domain publik dari Project Gutenberg.' AS description, 'https://www.gutenberg.org/ebooks/bookshelf/20' AS url
  UNION ALL
  SELECT 'Standard Ebooks' AS title, 'Standard Ebooks' AS author, 'Sastra Klasik' AS directory, 'Ebook domain publik yang diedit dan diformat ulang dengan rapi.' AS description, 'https://standardebooks.org/' AS url
  UNION ALL
  SELECT 'ManyBooks' AS title, 'ManyBooks' AS author, 'Sastra Klasik' AS directory, 'Koleksi ebook domain publik dan buku gratis dari berbagai genre.' AS description, 'https://manybooks.net/' AS url
  UNION ALL
  SELECT 'Feedbooks Public Domain' AS title, 'Feedbooks' AS author, 'Sastra Klasik' AS directory, 'Katalog buku domain publik dalam format EPUB dan Kindle.' AS description, 'https://www.feedbooks.com/publicdomain' AS url
  UNION ALL
  SELECT 'Open Culture - Free eBooks' AS title, 'Open Culture' AS author, 'Sastra Klasik' AS directory, 'Daftar buku gratis dari perpustakaan domain publik dan open access.' AS description, 'https://www.openculture.com/free_ebooks' AS url
  UNION ALL
  SELECT 'Free Kids Books' AS title, 'Free Kids Books' AS author, 'Bacaan Anak' AS directory, 'Buku cerita anak domain publik dan buku berlisensi terbuka.' AS description, 'https://freekidsbooks.org/' AS url
  UNION ALL
  SELECT 'StoryWeaver' AS title, 'Pratham Books' AS author, 'Bacaan Anak' AS directory, 'Ribuan buku cerita anak gratis dalam berbagai bahasa, termasuk bahasa Indonesia.' AS description, 'https://storyweaver.org.in/en' AS url
  UNION ALL
  SELECT 'Book Dash' AS title, 'Book Dash' AS author, 'Bacaan Anak' AS directory, 'Buku cerita anak berlisensi CC BY 4.0 yang bebas dibaca, dibagikan, dan diterjemahkan.' AS description, 'https://bookdash.org/books/' AS url
  UNION ALL
  SELECT 'Global Digital Library' AS title, 'Global Digital Library' AS author, 'Bacaan Anak' AS directory, 'Ribuan buku bacaan anak dalam lebih dari 100 bahasa yang dapat dibaca dan diunduh.' AS description, 'https://digitallibrary.io/' AS url
  UNION ALL
  SELECT 'International Children Digital Library' AS title, 'ICDL' AS author, 'Bacaan Anak' AS directory, 'Perpustakaan digital buku anak dari berbagai negara dan bahasa.' AS description, 'https://www.childrenslibrary.org/' AS url
  UNION ALL
  SELECT 'Wikibooks Bahasa Indonesia' AS title, 'Wikimedia' AS author, 'Ensiklopedia & Referensi' AS directory, 'Buku pelajaran dan referensi bebas berbahasa Indonesia yang dapat disunting siapa saja.' AS description, 'https://id.wikibooks.org/wiki/Halaman_Utama' AS url
  UNION ALL
  SELECT 'Wikisumber Bahasa Indonesia' AS title, 'Wikimedia' AS author, 'Ensiklopedia & Referensi' AS directory, 'Naskah dan sumber teks domain publik serta berlisensi bebas berbahasa Indonesia.' AS description, 'https://id.wikisource.org/wiki/Halaman_Utama' AS url
  UNION ALL
  SELECT 'Wikibooks English' AS title, 'Wikimedia' AS author, 'Ensiklopedia & Referensi' AS directory, 'Buku teks dan panduan belajar terbuka berbahasa Inggris.' AS description, 'https://en.wikibooks.org/wiki/Main_Page' AS url
  UNION ALL
  SELECT 'Wikisource English' AS title, 'Wikimedia' AS author, 'Ensiklopedia & Referensi' AS directory, 'Sumber teks domain publik berbahasa Inggris.' AS description, 'https://en.wikisource.org/wiki/Main_Page' AS url
  UNION ALL
  SELECT 'Internet Archive Texts' AS title, 'Internet Archive' AS author, 'Perpustakaan Digital' AS directory, 'Koleksi teks, buku, dan dokumen digital gratis dari seluruh dunia.' AS description, 'https://archive.org/details/texts' AS url
  UNION ALL
  SELECT 'Digital Public Library of America' AS title, 'DPLA' AS author, 'Perpustakaan Digital' AS directory, 'Portal koleksi digital terbuka dari perpustakaan dan museum Amerika.' AS description, 'https://dp.la/' AS url
) v
WHERE NOT EXISTS (SELECT 1 FROM digital_books d WHERE d.url = v.url);
`,
	},
	{
		// Earlier versions seeded directory-level links. Replace them with the
		// concrete book-title entries inserted by seedDigitalBookLinks, while
		// keeping link entries created by staff (uploaded_by is set).
		name: "0008_digital_books_cleanup_directory_links",
		sql: `
DELETE FROM digital_books WHERE file_path = '' AND uploaded_by IS NULL;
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
		if m.rebuild {
			if err := applyRebuild(db, m); err != nil {
				return err
			}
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

// applyRebuild runs a table-rebuilding migration. Foreign key enforcement is
// disabled first because DROP TABLE on a parent table would otherwise fire the
// child's ON DELETE CASCADE and delete every loan and fine. PRAGMA foreign_keys
// is a no-op inside a transaction, hence the pragma is toggled on the
// connection outside the transaction that wraps the DDL.
func applyRebuild(db *sql.DB, m migration) error {
	ctx := context.Background()

	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire connection for %s: %w", m.name, err)
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		return fmt.Errorf("disable foreign keys for %s: %w", m.name, err)
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin %s: %w", m.name, err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, m.sql); err != nil {
		return fmt.Errorf("apply %s: %w", m.name, err)
	}

	rows, err := tx.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		return fmt.Errorf("foreign key check for %s: %w", m.name, err)
	}
	orphaned := rows.Next()
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("foreign key check for %s: %w", m.name, err)
	}
	if orphaned {
		return fmt.Errorf("apply %s: rebuild left orphaned foreign key references", m.name)
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (migration, applied_at) VALUES (?, ?)`,
		m.name, time.Now().UTC().Format(time.RFC3339),
	); err != nil {
		return fmt.Errorf("record %s: %w", m.name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit %s: %w", m.name, err)
	}

	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = ON`); err != nil {
		return fmt.Errorf("restore foreign keys after %s: %w", m.name, err)
	}
	return nil
}
