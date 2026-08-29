# Sistem Perpustakaan Sekolah

Sistem informasi perpustakaan berbasis web untuk sekolah SMP. Dibangun dengan **Laravel 10** + **Livewire 4** + **Tailwind CSS**.

## Fitur

### 🔹 Website Publik
- **Beranda** — Landing page dengan statistik, pengumuman, dan karya sastra unggulan
- **Katalog Buku** — Pencarian dan filter buku oleh kategori
- **Pojok Literasi** — Karya sastra siswa (cerpen, puisi, esai, review buku, artikel)
- **SOP Perpustakaan** — Tata tertib dengan accordion sections
- **Profil Perpustakaan** — Visi/misi, sejarah, fasilitas, staf, kontak
- **FAQ** — Pertanyaan umum dengan accordion dynamic
- **Pengumuman** — Informasi terbaru dari admin
- **Statistik** — Grafik kunjungan, peminjaman, dan kategori populer
- **Buku Tamu** — Formulir saran dan testimonial
- **Log Kunjungan** — Pencatatan kunjungan (siswa/non-anggota)

### 🔹 Admin Panel
- **Dashboard** — Ringkasan data peminjaman, denda, dan kunjungan
- **Manajemen Buku** — CRUD buku + import CSV massal
- **Manajemen Kategori** — CRUD kategori buku
- **Manajemen Siswa** — CRUD siswa + import CSV massal
- **Proses Peminjaman** — Pencarian siswa (NISN/nama) dengan autocomplete + pilihan buku dengan search
- **Pengembalian Buku** — Proses pengembalian dengan perhitungan denda otomatis
- **Manajemen Denda** — Pembayaran denda
- **Laporan** — Peminjaman, pengembalian, denda, inventaris
- **Karya Sastra** — Moderasi karya sastra siswa
- **Pengumuman** — CRUD pengumuman
- **Pengaturan** — Identitas, jam buka, aturan peminjaman, konten SOP/Profil/FAQ

### 🔹 Pustakawan
- Akses sama dengan admin (kecuali pengaturan dan manajemen pengguna)

### 🔹 Siswa
- **Dashboard** — Info peminjaman aktif, denda, akses cepat
- **Riwayat Peminjaman** — Daftar peminjaman dan pengembalian
- **Submit Karya Sastra** — Kirim cerpen, puisi, esai, dll

## Tech Stack

| Komponen | Teknologi |
|----------|-----------|
| Backend | PHP 8.1, Laravel 10 |
| Frontend | Livewire 4, Alpine.js, Tailwind CSS (CDN) |
| Database | MySQL |
| Auth | NISN+password (siswa), Email+password (admin/pustakawan) |
| Testing | PHPUnit 10, 82 tests |

## Instalasi

```bash
# Clone repository
git clone <url>
cd perpus

# Install dependencies
composer install

# Setup environment
cp .env.example .env
php artisan key:generate

# Database setup
php artisan migrate:fresh --seed

# Jalankan server
php artisan serve
```

## Akun Test

| Role | Login | Password |
|------|-------|----------|
| Admin | admin@perpus.sch.id | password |
| Pustakawan | pustakawan@perpus.sch.id | password |
| Siswa | NISN: 0081234001 | password |
| Siswa | NISN: 0081234002 | password |

## Perintah Umum

```bash
# Jalankan server development
php artisan serve

# Jalankan semua test
php artisan test

# Jalankan test tertentu
php artisan test --filter=loan

# Clear cache
php artisan optimize:clear

# Re-seed database
php artisan migrate:fresh --seed

# Code style check
./vendor/bin/pint --test
```

## Struktur Project

```
├── app/
│   ├── Http/Controllers/    # ImportController
│   ├── Livewire/            # Komponen Livewire
│   │   ├── Auth/            # Login, Register
│   │   ├── Book/            # BookList, BookForm, BookImport
│   │   ├── Category/        # CategoryList
│   │   ├── Dashboard/       # DashboardAdmin, DashboardPustakawan, SiswaDashboard
│   │   ├── Fine/            # FineList, FineProcess
│   │   ├── GuestBook/       # GuestBookForm, GuestBookList
│   │   ├── Loan/            # LoanList, LoanProcess, LoanReturn, LoanHistory
│   │   ├── LiteraryWork/    # LiteraryWorkList, LiteraryWorkForm
│   │   ├── Announcement/    # AnnouncementList, AnnouncementForm
│   │   ├── PublicPage/      # Katalog, Statistik, Sop, Profil, Faq, etc.
│   │   ├── Report/          # ReportLoan, ReportFine, etc.
│   │   ├── Settings/        # SettingsPage
│   │   ├── User/            # UserList, StudentImport
│   │   └── VisitLog/        # VisitLogForm, VisitLogList
│   └── Models/              # Eloquent models
├── database/
│   ├── migrations/          # Database migrations
│   └── seeders/             # Database seeder
├── resources/views/
│   ├── components/          # Layout components
│   └── livewire/            # Livewire blade views
├── routes/web.php           # Web routes
└── tests/Feature/           # Feature tests (82 tests)
```

## Aturan Peminjaman

- Maksimal **3 buku** per siswa
- Durasi peminjaman **7 hari**
- Perpanjangan **1x** (+7 hari, jika tidak ada antrian)
- Denda **Rp 500/hari/buku** (tidak ada grace period)

## Lisensi

MIT License
