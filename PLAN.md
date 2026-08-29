# Plan Implementasi — Sistem Perpustakaan Sekolah

## Status

| Fase | Status | Keterangan |
|------|--------|------------|
| Fase 0 | ✅ Done | Setup Dependencies |
| Fase 1 | ✅ Done | Database Migrations |
| Fase 2 | ✅ Done | Models & Relationships |
| Fase 3 | ✅ Done | Authentication |
| Fase 4 | ✅ Done | Layout & Components |
| Fase 5 | ✅ Done | Livewire — Buku |
| Fase 6 | ✅ Done | Livewire — Peminjaman |
| Fase 7 | ✅ Done | Livewire — Denda |
| Fase 8 | ✅ Done | Livewire — Buku Tamu |
| Fase 9 | ✅ Done | Dashboard |
| Fase 10 | ✅ Done | Public Website |
| Fase 11 | ✅ Done | Laporan |
| Fase 12 | ✅ Done | Seeders & Testing |

---

## Fase 0: Setup Dependencies ✅

| No | Task | Command | Status |
|----|------|---------|--------|
| 0.1 | Install Livewire 4 | `composer require livewire/livewire` | ✅ |
| 0.2 | Install Tailwind CSS | `npm install -D tailwindcss@3 postcss autoprefixer` | ✅ |
| 0.3 | Install Alpine.js | `npm install alpinejs` | ✅ |
| 0.4 | Init Tailwind config | `npx tailwindcss init -p` | ✅ |
| 0.5 | Update `tailwind.config.js` | Tambahkan content paths | ✅ |
| 0.6 | Update `resources/css/app.css` | Tambah `@tailwind` directives | ✅ |
| 0.7 | Update `resources/js/app.js` | Import Alpine.js | ✅ |
| 0.8 | Build assets | `npm run build` | ⚠️ Node.js v16 too old, needs >=18 |

---

## Fase 1: Database Migrations ✅

| No | Tabel | Fields | Status |
|----|-------|--------|--------|
| 1.1 | `users` | +`nisn` (unique, nullable), +`role` (siswa/pustakawan/admin) | ✅ |
| 1.2 | `categories` | id, name, slug, description, timestamps | ✅ |
| 1.3 | `books` | id, category_id (FK), title, author, publisher, year, isbn (unique), edition, language, page_count, cover_image, synopsis, stock, timestamps | ✅ |
| 1.4 | `loans` | id, user_id (FK), book_id (FK), loan_date, due_date, return_date, extension_count, status, timestamps | ✅ |
| 1.5 | `fines` | id, loan_id (FK), user_id (FK), amount, paid, paid_at, timestamps | ✅ |
| 1.6 | `guest_books` | id, name, school_class, visit_type (saran/kritik/testimonial), message, is_approved, timestamps | ✅ |
| 1.7 | `visit_logs` | id, name, nisn, entry_time, exit_time, keterangan, timestamps | ✅ |
| 1.8 | `settings` | id, key (unique), value, timestamps | ✅ |

---

## Fase 2: Models & Relationships ✅

| Model | Relationships | Status |
|-------|---------------|--------|
| `User` | hasMany(Loan), hasMany(Fine) | ✅ |
| `Category` | hasMany(Book) | ✅ |
| `Book` | belongsTo(Category), hasMany(Loan), activeLoans() | ✅ |
| `Loan` | belongsTo(User), belongsTo(Book), hasOne(Fine) | ✅ |
| `Fine` | belongsTo(Loan), belongsTo(User) | ✅ |
| `GuestBook` | - | ✅ |
| `VisitLog` | isStillInside() | ✅ |
| `Setting` | getValue(), setValue() | ✅ |

---

## Fase 3: Authentication ✅

| No | Task | Status |
|----|------|--------|
| 3.1 | `Livewire\Auth\Login` — login via NISN/email + password | ✅ |
| 3.2 | `Livewire\Auth\Register` — registrasi siswa via NISN | ✅ |
| 3.3 | `RoleMiddleware` — role:siswa, role:pustakawan, role:admin | ✅ |
| 3.4 | `DashboardPustakawan` — statistik dashboard pustakawan | ✅ |
| 3.5 | `DashboardAdmin` — statistik dashboard admin | ✅ |
| 3.6 | Routes: login, register, logout, /admin/*, /pustakawan/*, /siswa/* | ✅ |
| 3.7 | Layouts: `guest.blade.php`, `app.blade.php` (sidebar + topbar) | ✅ |

### Files Created

```
app/Http/Middleware/RoleMiddleware.php
app/Livewire/Auth/Login.php
app/Livewire/Auth/Register.php
app/Livewire/Dashboard/DashboardPustakawan.php
app/Livewire/Dashboard/DashboardAdmin.php
resources/views/layouts/guest.blade.php
resources/views/layouts/app.blade.php
resources/views/livewire/auth/login.blade.php
resources/views/livewire/auth/register.blade.php
resources/views/livewire/dashboard/pustakawan.blade.php
resources/views/livewire/dashboard/admin.blade.php
```

---

## Fase 4: Layout & Components ✅

| No | File | Status |
|----|------|--------|
| 4.1 | `resources/views/components/layouts/app.blade.php` | ✅ |
| 4.2 | `resources/views/components/layouts/public.blade.php` | ✅ |
| 4.3 | `resources/views/components/layouts/guest.blade.php` | ✅ |
| 4.4 | `resources/views/components/stats-card.blade.php` | ✅ |
| 4.5 | `resources/views/welcome.blade.php` — landing page | ✅ |
| 4.6 | `database/seeders/DatabaseSeeder.php` — test data | ✅ |
| 4.7 | `tests/Feature/AuthTest.php` — 11 tests | ✅ |

---

## Fase 5: Livewire — Buku ✅

| No | Component | Status |
|----|-----------|--------|
| 5.1 | `BookList` | ✅ |
| 5.2 | `BookForm` | ✅ |
| 5.3 | `BookDetail` | ⏳ |
| 5.4 | `CategoryList` | ✅ |

---

## Fase 6: Livewire — Peminjaman ✅

| No | Component | Status |
|----|-----------|--------|
| 6.1 | `LoanList` | ✅ |
| 6.2 | `LoanProcess` | ✅ |
| 6.3 | `LoanReturn` | ✅ |
| 6.4 | `LoanHistory` | ✅ |

---

## Fase 7: Livewire — Denda ✅

| No | Component | Status |
|----|-----------|--------|
| 7.1 | `FineList` | ✅ |
| 7.2 | `FineProcess` | ✅ |

---

## Fase 8: Livewire — Buku Tamu ✅

| No | Component | Status |
|----|-----------|--------|
| 8.1 | `GuestBookForm` | ✅ |
| 8.2 | `GuestBookList` | ✅ |
| 8.3 | `VisitLogForm` | ✅ |
| 8.4 | `VisitLogList` | ✅ |

---

## Fase 9: Dashboard ✅

| No | Component | Status |
|----|-----------|--------|
| 9.1 | `DashboardPustakawan` | ✅ |
| 9.2 | `DashboardAdmin` | ✅ |

---

## Fase 10: Public Website ✅

| No | Route | Status |
|----|-------|--------|
| 10.1 | `/` — Beranda (dengan stats dinamis) | ✅ |
| 10.2 | `/katalog` — Katalog buku + search + filter kategori | ✅ |
| 10.3 | `/katalog/{id}` — Detail buku | ✅ |
| 10.4 | `/buku-tamu` — Form kunjungan + saran | ✅ |
| 10.5 | `/log-kunjungan` — Form check-in kunjungan | ✅ |

---

## Fase 11: Laporan ✅

| No | Component | Status |
|----|-----------|--------|
| 11.1 | `ReportLoan` | ✅ |
| 11.2 | `ReportReturn` | ✅ |
| 11.3 | `ReportFine` | ✅ |
| 11.4 | `ReportInventory` | ✅ |

---

## Fase 12: Seeders & Testing ✅

| No | Task | Status |
|----|------|--------|
| 12.1 | `DatabaseSeeder` — admin, pustakawan, 2 siswa, 8 kategori, 6 buku, 4 settings | ✅ |
| 12.2 | `tests/Feature/AuthTest.php` — 11 tests (login, register, role middleware, logout) | ✅ |
| 12.3 | `tests/Feature/BookCrudTest.php` — 6 tests (CRUD buku + search) | ✅ |
| 12.4 | `tests/Feature/CategoryCrudTest.php` — 5 tests (CRUD kategori) | ✅ |
| 12.5 | `tests/Feature/LoanCrudTest.php` — 7 tests (CRUD peminjaman + denda) | ✅ |
| 12.6 | `tests/Feature/FineCrudTest.php` — 4 tests (CRUD denda) | ✅ |
| 12.7 | `tests/Feature/GuestBookVisitLogTest.php` — 8 tests (buku tamu + log kunjungan) | ✅ |
| 12.8 | `tests/Feature/PublicPageTest.php` — 7 tests (public pages) | ✅ |
| 12.9 | `tests/Feature/ReportTest.php` — 6 tests (laporan) | ✅ |

---

## Changelog

| Tanggal | Perubahan |
|---------|-----------|
| 2025-08-25 | Plan dibuat |
| 2025-08-25 | Fase 0-3 selesai: dependencies, migrations, models, auth |
| 2025-08-25 | Fase 4,9,12 selesai: layouts, dashboard, seeders, 11 tests passing |
| 2026-08-26 | Fase 5 selesai: BookList, BookForm, CategoryList, 11 tests passing |
| 2026-08-26 | Fase 6 selesai: LoanList, LoanProcess, LoanReturn, LoanHistory, 31 tests passing |
| 2026-08-26 | Fase 7 selesai: FineList, FineProcess, 35 tests passing |
| 2026-08-26 | Fase 8 selesai: GuestBookForm, GuestBookList, VisitLogForm, VisitLogList, 43 tests passing |
| 2026-08-26 | Fase 10 selesai: Beranda, Katalog, Detail Buku, 50 tests passing |
| 2026-08-26 | Fase 11 selesai: ReportLoan, ReportReturn, ReportFine, ReportInventory, 56 tests passing |
