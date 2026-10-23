# Sistem Perpustakaan Sekolah

Sistem informasi perpustakaan berbasis web untuk sekolah SMP. Dibangun dengan **Go** (standard library `net/http`) + **SQLite**, dengan frontend statis (Alpine.js + Tailwind CSS via CDN) yang memanggil JSON API.

## Fitur

### 🔹 Website Publik

- **Beranda** — statistik ringkas, pengumuman terbaru, karya unggulan, buku terbaru
- **Katalog Buku** — pencarian dan filter buku (hanya yang tersedia)
- **Pojok Literasi** — karya sastra siswa (cerpen, puisi, esai, review buku, artikel) + form pengiriman
- **SOP Perpustakaan** — tata tertib dengan accordion sections
- **Profil Perpustakaan** — visi/misi, sejarah, fasilitas, staf, kontak
- **FAQ** — pertanyaan umum dengan accordion
- **Pengumuman** — daftar dan detail (Markdown)
- **Statistik** — kunjungan web, kunjungan perpustakaan, peminjaman, kategori populer
- **Buku Tamu / Hubungi Kami** — formulir saran & testimonial
- **Log Kunjungan** — kios check-in (siswa via NISN, atau pengunjung umum)

### 🔹 Panel Admin

- **Dashboard** — ringkasan buku, peminjaman, denda, kunjungan
- **Manajemen Buku** — CRUD + upload cover + import CSV
- **Manajemen Kategori** — CRUD kategori
- **Manajemen Pengguna** — CRUD pengguna + import CSV siswa
- **Peminjaman / Pengembalian** — proses pinjam (pilih anggota lalu satu/lebih buku
  lewat pencarian seperti select2), kembali (denda otomatis), perpanjangan
- **Denda** — pencarian dan pelunasan
- **Laporan** — peminjaman, pengembalian, denda, inventaris, kunjungan, riwayat peminjaman (+ export CSV)
- **Karya Sastra** — moderasi (setujui/tolak/unggulan)
- **Pengumuman** — CRUD + publikasi
- **Pengaturan** — identitas, jam buka, aturan peminjaman, konten SOP/Profil/FAQ

### 🔹 Pustakawan

- Akses sama dengan admin, kecuali pengaturan, karya sastra, dan pengumuman (admin-only)

### 🔹 Siswa

- **Dashboard** — peminjaman aktif, jatuh tempo dekat, denda
- **Peminjaman Saya** — riwayat peminjaman dan denda

## Tech Stack

| Komponen | Teknologi                                             |
| -------- | ----------------------------------------------------- |
| Backend  | Go (net/http,`ServeMux` method+path routing)        |
| Database | SQLite (`mattn/go-sqlite3`, CGO)                    |
| Auth     | Opaque bearer token (hashed at rest), bcrypt password |
| Frontend | HTML statis + Alpine.js + Tailwind CDN +`marked.js` |
| Testing  | Go`testing` + `net/http/httptest`                 |

Go dependencies: `github.com/mattn/go-sqlite3`, `golang.org/x/crypto` (bcrypt).

## Menjalankan

```bash
# Prasyarat: Go 1.24+ dan C toolchain (untuk CGO)
go build ./...
go run ./cmd/perpus
```

Server berjalan di `http://localhost:8080`. Database SQLite dibuat otomatis di
`data/perpus.db` (migrasi + seed data awal dijalankan saat pertama kali).

Konfigurasi lewat environment variable (lihat `.env.example`): `PORT`, `DB_PATH`,
`UPLOAD_DIR`, `TOKEN_TTL`, `REMEMBER_TTL`, `BCRYPT_COST`.

## Akun Test

| Role       | Login                    | Password |
| ---------- | ------------------------ | -------- |
| Admin      | admin@perpus.sch.id      | password |
| Pustakawan | pustakawan@perpus.sch.id | password |
| Siswa      | NISN: 0081234001         | password |
| Siswa      | NISN: 0081234002         | password |

## Perintah Umum

```bash
# Build
go build ./...

# Jalankan server
go run ./cmd/perpus

# Jalankan semua test
go test ./...

# Jalankan test tertentu
go test ./internal/router/ -run TestMaxBorrowLimit -v

# Format & static analysis
gofmt -w .
go vet ./...
```

## Struktur Project

```
├── cmd/perpus/main.go        # Entrypoint (config, DB, migrate, seed, serve)
├── internal/
│   ├── config/               # Konfigurasi dari environment
│   ├── database/             # Buka SQLite, migrasi, seeder
│   ├── models/               # Tipe domain + JSON tags
│   ├── store/                # Lapisan akses data (SQL, transaksi)
│   ├── auth/                 # bcrypt, token, middleware
│   ├── handlers/             # Handler HTTP per resource
│   ├── router/               # Tabel rute + middleware
│   ├── httpx/                # Helper JSON, paginasi, validasi
│   ├── content/              # Parser SOP/Profil
│   └── timeutil/             # Format tanggal/timestamp
├── web/static/               # Frontend (HTML, JS) — di-embed ke binary
└── data/                     # SQLite + uploads (runtime, gitignored)
```

## API

Semua endpoint berada di `/api`. Autentikasi memakai header
`Authorization: Bearer <token>` yang didapat dari `POST /api/auth/login`.
Error validasi mengembalikan **422** dengan bentuk `{"errors": {"field": ["..."]}}`;
unauthenticated **401**, role tidak cocok **403**.

Resource utama: `auth`, `users`, `categories`, `books` (+ `import`),
`loans` (+ `return`, `extend`, `mine`), `fines`, `guest-books`, `visit-logs`,
`literary-works`, `announcements`, `settings`, `reports/*`, dan `public/*`.

## Aturan Peminjaman

- Maksimal **3 buku** per siswa
- Durasi peminjaman **7 hari**
- Perpanjangan **1x** (+7 hari, jika tidak ada peminjam lain pada buku yang sama)
- Denda **Rp 500/hari/buku** (tanpa grace period), dibuat saat pengembalian terlambat
- Angka aturan di atas berasal dari tabel `settings` (dapat diubah dari halaman Pengaturan)

## Catatan Migrasi

Aplikasi ini menggantikan implementasi Laravel 10 + Livewire sebelumnya. Seluruh
fitur telah diporting ke Go + SQLite. Dokumen `CONTEXT.md`, `PLAN.md`, dan `docs/`
adalah dokumentasi domain dari fase sebelumnya dan dipertahankan sebagai referensi.

## Lisensi

MIT License
