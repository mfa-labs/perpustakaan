# AGENTS.md — Laravel 10 (perpus)

## Stack

- **PHP 8.1** / **Laravel 10** / **Livewire 4** / **PHPUnit 10** / **Pint** (code style)
- **Alpine.js** for minimal JS interactivity
- **Sanctum** for API token auth
- **Vite** for frontend assets (requires Node.js >=18)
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

- `routes/web.php` — web routes (session auth)
- `routes/api.php` — API routes (Sanctum, prefixed `/api`)
- `app/Models/` — Eloquent models (User, Category, Book, Loan, Fine, GuestBook, VisitLog, Setting)
- `app/Livewire/` — Livewire components (Auth/, Dashboard/, Book/, Category/)
- `app/Http/Middleware/` — HTTP middleware (including RoleMiddleware)
- `database/migrations/` — migration files
- `database/factories/` — model factories
- `database/seeders/` — seeders
- `resources/views/livewire/` — Livewire blade views (auth/, dashboard/, book/, category/)
- `resources/views/layouts/` — layout templates (app.blade.php, guest.blade.php)
- `config/` — configuration files

## Auth

- Siswa login via **NISN + password** (default role: `siswa`)
- Pustakawan/Admin login via **email + password**
- Roles: `siswa`, `pustakawan`, `admin`
- Middleware: `role:siswa`, `role:pustakawan`, `role:admin`
- Routes: `/login`, `/register`, `/logout`
- Dashboard routes: `/admin/dashboard`, `/pustakawan/dashboard`, `/siswa/dashboard`
- Book routes: `/admin/books`, `/pustakawan/books`
- Category routes: `/admin/categories`, `/pustakawan/categories`
- Loan routes: `/admin/loans`, `/pustakawan/loans`, `/siswa/loans`

## Conventions

- Routes registered in `routes/web.php` — web routes get `web` middleware, API routes get `api` middleware + `/api` prefix
- Tests use `RefreshDatabase` trait for DB isolation
- `.env` required for runtime — copy `.env.example` if missing
- `APP_ENV=testing` set in `phpunit.xml` for test environment
- Prefer Livewire components over traditional controllers for interactive UI
- Livewire views live in `resources/views/livewire/` — named after the component (e.g., `BookList.php` → `book-list.blade.php`)
- Livewire components use `->layout('components.layouts.app')` for authenticated pages, `->layout('components.layouts.guest')` for public pages

## Gotchas

- PHP 8.1 minimum — don't use PHP 8.2+ only features
- Sanctum token auth requires `php artisan migrate` first
- `php artisan optimize:clear` is needed when config/routes change in development
- Vite build requires Node.js >=18 (current system has v16.19.1 — `npm run build` will fail)
- Migration timestamps must be sequential for foreign keys — use suffixes (e.g., `083819a`) if needed

## Database Schema

Key relationships:
- `users` → `loans` (one-to-many)
- `users` → `fines` (one-to-many)
- `categories` → `books` (one-to-many)
- `books` → `loans` (one-to-many)
- `loans` → `fines` (one-to-one)

Borrowing rules (hardcoded in logic):
- Max 3 books per student
- 7 days loan duration
- 1x extension allowed (+7 days, if no queue)
- Fine: Rp 500/day/book
- No grace period
