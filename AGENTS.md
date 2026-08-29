# AGENTS.md — Laravel 10 (perpus)

## Stack

- **PHP 8.1** / **Laravel 10** / **Livewire 4** / **PHPUnit 10** / **Pint** (code style)
- **Alpine.js** for minimal JS interactivity
- **Tailwind CSS CDN** for styling (Vite not available — Node.js v16.19.1)
- **MySQL** default DB (`.env.example`)

## Commands

```bash
# Dev server
php artisan serve

# Run tests (all)
php artisan test

# Run a single test file
php artisan test tests/Feature/ExampleTest.php

# Run a single test method
php artisan test --filter=testName

# Code style (Pint)
./vendor/bin/pint

# Pint dry-run (check only)
./vendor/bin/pint --test

# Clear caches
php artisan optimize:clear
php artisan config:clear && php artisan route:clear && php artisan view:clear

# Database
php artisan migrate
php artisan migrate:fresh --seed
php artisan db:seed

# Livewire
php artisan make:livewire ComponentName
php artisan make:livewire ComponentName --test
```

## Structure

- `routes/web.php` — all web routes (public, admin, pustakawan, siswa)
- `app/Http/Controllers/ImportController.php` — CSV import (book, student, template download)
- `app/Models/` — Eloquent models (User, Category, Book, Loan, Fine, GuestBook, VisitLog, Setting, LiteraryWork, Announcement, PageVisit)
- `app/Livewire/` — Livewire components
- `app/Http/Middleware/RoleMiddleware.php` — role-based access control
- `app/Http/Middleware/TrackVisit.php` — page visit tracking (added to web group)
- `database/migrations/` — migration files
- `database/seeders/DatabaseSeeder.php` — seed data (users, books, settings, literary works, announcements)
- `resources/views/livewire/` — Livewire blade views
- `resources/views/components/layouts/` — layout templates (app.blade.php, public.blade.php, guest.blade.php)
- `resources/views/components/ui/` — reusable UI components (search-select.blade.php)

## Auth

- Siswa login via **NISN + password** (default role: `siswa`)
- Pustakawan/Admin login via **email + password**
- Roles: `siswa`, `pustakawan`, `admin`
- Middleware: `role:siswa`, `role:pustakawan`, `role:admin`

## Routes

### Public Routes
| Route | Name | Description |
|-------|------|-------------|
| `/` | — | Landing page |
| `/katalog` | `public.katalog` | Katalog buku |
| `/katalog/{id}` | `public.book` | Detail buku |
| `/statistik` | `public.statistik` | Statistik perpustakaan |
| `/pojok-literasi` | `public.literary-works` | Karya sastra |
| `/pojok-literasi/kirim` | `public.literary-work.submit` | Submit karya |
| `/sop` | `public.sop` | Tata tertib |
| `/profil` | `public.profil` | Profil perpustakaan |
| `/faq` | `public.faq` | FAQ |
| `/pengumuman` | `public.announcements` | Pengumuman |
| `/buku-tamu` | `public.guest-book` | Buku tamu |
| `/log-kunjungan` | `public.visit-log` | Log kunjungan |

### Admin Routes (prefix: `/admin`)
| Route | Name | Description |
|-------|------|-------------|
| `/dashboard` | `admin.dashboard` | Dashboard admin |
| `/books` | `admin.books.index` | Daftar buku |
| `/books/create` | `admin.books.create` | Tambah buku |
| `/books/{id}/edit` | `admin.books.edit` | Edit buku |
| `/books/import` | `admin.books.import` | Import buku CSV |
| `/books/import-template` | `admin.books.import-template` | Download template buku |
| `/categories` | `admin.categories.index` | Daftar kategori |
| `/users` | `admin.users.index` | Daftar siswa |
| `/users/import` | `admin.users.import` | Import siswa CSV |
| `/users/import-template` | `admin.users.import-template` | Download template siswa |
| `/loans` | `admin.loans.index` | Daftar peminjaman |
| `/loans/create` | `admin.loans.create` | Proses peminjaman |
| `/loans/return` | `admin.loans.return` | Proses pengembalian |
| `/fines` | `admin.fines.index` | Daftar denda |
| `/fines/pay` | `admin.fines.pay` | Proses bayar denda |
| `/guest-books` | `admin.guest-books.index` | Daftar buku tamu |
| `/visit-logs` | `admin.visit-logs.index` | Log kunjungan |
| `/literary-works` | `admin.literary-works.index` | Daftar karya sastra |
| `/announcements` | `admin.announcements.index` | Daftar pengumuman |
| `/settings` | `admin.settings` | Pengaturan |
| `/reports/*` | — | Laporan (loans, returns, fines, inventory) |

### Pustakawan Routes (prefix: `/pustakawan`)
Sama dengan admin (kecuali settings)

### Siswa Routes (prefix: `/siswa`)
| Route | Name | Description |
|-------|------|-------------|
| `/dashboard` | `siswa.dashboard` | Dashboard siswa |
| `/loans` | `siswa.loans.index` | Riwayat peminjaman |

## Database Schema

Key relationships:
- `users` → `loans` (one-to-many)
- `users` → `fines` (one-to-many)
- `categories` → `books` (one-to-many)
- `books` → `loans` (one-to-many)
- `loans` → `fines` (one-to-one)
- `literary_works` — karya sastra siswa (approved, featured)
- `announcements` — pengumuman admin
- `page_visits` — tracking kunjungan halaman
- `settings` — pengaturan sistem (key-value)

Borrowing rules:
- Max 3 books per student
- 7 days loan duration
- 1x extension allowed (+7 days, if no queue)
- Fine: Rp 500/day/book
- No grace period

## Conventions

- Routes registered in `routes/web.php`
- Tests use `RefreshDatabase` trait
- Livewire for interactive UI, Controllers for file upload/import
- Livewire views in `resources/views/livewire/`
- Livewire components use `->layout('components.layouts.app')` for authenticated pages
- Plain Blade views use `<x-layouts.app>` wrapper
- Import uses plain HTML form + Controller (not Livewire file upload)

## Gotchas

- PHP 8.1 minimum — don't use PHP 8.2+ only features
- `php artisan optimize:clear` needed when config/routes change
- Tailwind CSS via CDN (Vite not available — Node.js v16.19.1)
- Do NOT run `migrate:fresh` unless necessary — user data will be lost
- Livewire file uploads (`WithFileUploads`) unreliable in this setup — use Controller for file upload
- Search-select uses Alpine.js `searchSelect` component defined in layout scripts
- FAQ content stored as JSON in `settings` table (`faq_content` key)
- SOP/Profil content stored as Markdown in `settings` table, parsed by components

## Tests

82 tests, 144 assertions — run with `php artisan test`
