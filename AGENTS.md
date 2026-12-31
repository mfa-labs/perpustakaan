# AGENTS.md — Go + SQLite (perpus)

## Stack

- **Go** (standard library `net/http`; `ServeMux` with method + path patterns, requires Go 1.22+)
- **SQLite** via `github.com/mattn/go-sqlite3` (CGO — requires a C toolchain)
- **golang.org/x/crypto/bcrypt** for password hashing
- **Frontend**: static HTML in `web/static/`, Alpine.js + Tailwind CSS via CDN, `marked.js` for Markdown
- No Node/Vite build step; the frontend is embedded into the binary with `//go:embed`
- Auth: opaque bearer tokens (SHA-256 hashed at rest), role-based middleware

## Commands

```bash
# Run the server (boots control plane, snapshots seed template, serves by Host)
go run ./cmd/perpus

# Build
go build ./...

# Run tests (all)
go test ./...

# Run one test
go test ./internal/router/ -run TestMaxBorrowLimit -v

# Format and static analysis
gofmt -w .
go vet ./...
```

Configuration is read from environment variables: `PORT` (8080), `DB_PATH`
(`data/perpus.db`, legacy seed source), `UPLOAD_DIR` (`data/uploads`, legacy seed
source), `CONTROL_DB_PATH` (`data/control.db`), `TENANTS_DIR` (`data/tenants`),
`SEED_DIR` (`data/seed`), `PLATFORM_DOMAINS` (local dev `su.gradiva.test`;
produksi `su.gradiva.biz.id`), `TENANT_BASE_DOMAIN` (local dev `gradiva.test`;
produksi `gradiva.biz.id`), `DEFAULT_DOMAINS` (local dev `demo.gradiva.test`),
`DEFAULT_TENANT_SLUG` (`demo`), `PLATFORM_ADMIN_EMAIL` (local dev
`superadmin@gradiva.test`), `PLATFORM_ADMIN_PASSWORD`, `CLOUDFLARE_API_TOKEN`,
`CLOUDFLARE_ZONE_ID`, `CLOUDFLARE_API_BASE`, `CLOUDFLARE_PROXIED`,
`FLY_API_TOKEN`, `FLY_APP_NAME`, `FLY_API_BASE`, `TOKEN_TTL` (24h),
`REMEMBER_TTL` (720h), `BCRYPT_COST` (10).
CLI subcommands in `cmd/perpus`: `setup-domain` and `domain-status` (bootstrap
`*.gradiva.biz.id`), and `dev-hosts` (print `/etc/hosts` entries for local dev).
Local dev scripts: `scripts/dev.sh` (starts server with `.test` domains and data
under `data/dev/`) and `scripts/dev-hosts.sh [--write]` (sync `/etc/hosts`).

## Structure

- `cmd/perpus/main.go` — entrypoint: load config, build tenant manager, serve;
  CLI subcommands `setup-domain`/`domain-status`/`dev-hosts`
- `internal/config/` — environment configuration + host normalization
- `scripts/dev.sh`, `scripts/dev-hosts.sh` — local `.test` domain dev server and hosts sync
- `internal/database/` — SQLite open (PRAGMAs, read-only variant), versioned migrations, seeder
- `internal/models/` — domain structs with JSON tags
- `internal/store/` — data access (raw SQL via `database/sql`); one file per aggregate
- `internal/tenant/` — control DB (versioned control migrations), domain resolution,
  per-tenant DB/upload runtime, frozen seed template, create/reset/clear tenant,
  tenant kind + domain automation metadata
- `internal/platform/` — platform admin auth + `/api/platform/*` tenant/domain management API
- `internal/domain/` — Cloudflare DNS client, Fly certificates client, base-domain
  wildcard setup + per-domain provisioning/refresh/cleanup
- `internal/auth/` — password hashing, token generation, `Middleware`/`RequireRole`/`Optional`
- `internal/handlers/` — HTTP handlers; `Handler` holds config and resolves the
  tenant store/upload dir from the request context
- `internal/router/` — host dispatch (platform vs tenant), route table, middleware, static files
- `internal/httpx/` — JSON envelope, pagination, validator, form helpers
- `internal/content/` — line-based parser for SOP/Profil settings text
- `internal/timeutil/` — date (YYYY-MM-DD) and timestamp (RFC3339 UTC) helpers
- `web/static/` — frontend HTML/JS served by the Go app (includes platform panel pages)
- `data/` — control DB, seed template, per-tenant DB/uploads (runtime, gitignored)

## Auth

- Siswa log in with **NISN + password**; admin/pustakawan with **email + password**
  (the login endpoint decides by whether `credentials` is an email)
- Roles: `siswa`, `pustakawan`, `admin`
- `POST /api/auth/login` returns a bearer token; send it as `Authorization: Bearer <token>`
- Middleware: `auth.Middleware` (401 when missing/invalid),
  `auth.RequireRole("admin")`, `auth.RequireRole("pustakawan","admin")` (403 on mismatch),
  `auth.Optional` (loads the user when a token is present, never rejects)
- Everyone on staff (admin + pustakawan) may manage books, users, loans, fines, and reports.
  Literary works, announcements, and settings writes are **admin-only**.
- **Platform admin** is separate from tenant users: stored in the control DB
  (`platform_admins`/`platform_tokens`), logs in through `/api/platform/auth/login`
  on a `PLATFORM_DOMAINS` host, and manages tenants. Tenant tokens never authorise
  platform routes and vice versa.

## Routes

All API routes live under `/api` and are registered in `internal/router/router.go`.
HTML pages are separate static files served by `pageRoutes`.

### API (selected)
| Area | Endpoints |
|------|-----------|
| Auth | `POST /api/auth/login`, `POST /api/auth/register`, `POST /api/auth/logout`, `GET /api/auth/me`, `PUT /api/auth/password` |
| Dashboard | `GET /api/dashboard` (role-aware) |
| Users | `GET/POST /api/users`, `PUT /api/users/{id}`, `GET /api/users/import/template`, `POST /api/users/import` |
| Categories | `GET/POST /api/categories`, `PUT/DELETE /api/categories/{id}` |
| Books | `GET/POST /api/books`, `GET/PUT/DELETE /api/books/{id}`, `GET /api/books/import/template`, `POST /api/books/import` |
| Loans | `GET/POST /api/loans` (POST takes `siswaId` + `bookIds[]`), `POST /api/loans/{id}/return`, `POST /api/loans/{id}/extend`, `GET /api/loans/mine` |
| Fines | `GET /api/fines`, `GET /api/fines/{id}`, `POST /api/fines/{id}/pay` |
| Guest book | `POST /api/guest-books` (public), `GET /api/guest-books`, `POST /api/guest-books/{id}/approve|reject` |
| Visit logs | `POST /api/visit-logs` (public), `GET /api/visit-logs`, `POST /api/visit-logs/{id}/checkout` |
| Literary works | `GET/POST /api/literary-works`, `GET/PUT/DELETE /api/literary-works/{id}`, `POST /{id}/approve|reject|feature` |
| Announcements | `GET/POST /api/announcements`, `PUT/DELETE /api/announcements/{id}`, `POST /{id}/publish` |
| Settings | `GET /api/settings` (staff), `PUT /api/settings` (admin) |
| Reports | `GET /api/reports/{loans,returns,fines,inventory,visit,loan-history}`, `.../visit/export`, `.../loan-history/export` |
| Public | `GET /api/public/{home,katalog,books/{id},statistik,literary-works,literary-works/{id},announcements,announcements/{id},sop,profil,organization,faq,contact-info}`, `GET /api/public/digital-books`, `GET /api/public/digital-books/directories` |
| Public writes | `POST /api/public/literary-works`, `POST /api/page-visits` |
| Platform (platform host only) | `POST /api/platform/auth/login`, `POST /api/platform/auth/logout`, `GET /api/platform/auth/me`; `GET/POST /api/platform/tenants`, `PUT /api/platform/tenants/{id}`, `POST /api/platform/tenants/{id}/domains`, `POST /api/platform/tenants/{id}/domains/{domain}/refresh`, `DELETE /api/platform/tenants/{id}/domains/{domain}`, `POST /api/platform/tenants/{id}/reset`, `POST /api/platform/tenants/{id}/clear`; `GET /api/platform/domains/status`, `POST /api/platform/domains/setup` |

All tenant endpoints resolve the tenant from the `Host` header; unknown hosts
return 404. `/api/health` and `/assets/` are served without tenant resolution.
Dispatch order: platform hosts → apex of `TENANT_BASE_DOMAIN` (serves
`web/static/agency.html`, the agency landing page) → tenant resolution. The apex
is reserved and cannot be added to a tenant.

### Pages
- Public: `/`, `/katalog`, `/katalog/{id}`, `/buku-digital`, `/statistik`, `/pojok-literasi`,
  `/pojok-literasi/kirim`, `/pojok-literasi/{id}`, `/sop`, `/profil`,
  `/struktur-organisasi`, `/faq`,
  `/pengumuman`, `/pengumuman/{id}`, `/hubungi-kami`, `/log-kunjungan`
- Auth shell: `/login`, `/register`, `/ganti-password`, `/app`, `/app/*`
  (dashboard, books, categories, users, loans, fines, guest-books, visit-logs,
  literary-works, announcements, settings, reports/*)
- The admin and pustakawan roles share the same `/app` pages; the sidebar
  (`web/static/assets/js/app.js`) renders nav items by role.
- Platform pages (served only on `PLATFORM_DOMAINS`): `/login` (`platform-login.html`),
  `/tenants` (`platform-tenants.html`), `/domains` (`platform-domains.html`); client
  helper `assets/js/platform.js` uses its own `perpus_platform_token` localStorage key.

## Conventions

- Handlers are methods on `*handlers.Handler`; one file per resource. Handlers
  must call `h.store(r)` and `h.uploadDir(r)` (never cache a store or upload path
  across requests) so every query/file is scoped to the request's tenant runtime.
- The store returns domain models and `sql.ErrNoRows` for missing rows.
  Handlers turn that into a 404 via `isNotFound`.
- Write responses with `httpx.JSON`; use `httpx.Error` (single message) and
  `httpx.Validation` (422 map) so the API contract stays consistent.
- List endpoints return `{"data": [...], "meta": {page, per_page, total, last_page}}`.
- Routes are registered in `internal/router/router.go`; every authenticated route
  lists `s.auth` first, then role middleware.
- Frontend pages live in `web/static/*.html` as multi-page documents. Each page
  provides markup inside `<template id="page-content">` and calls
  `App.mount(...)` (authenticated) or `Public.mount(...)` (public site).
  Shared helpers: `assets/js/api.js`, `ui.js`, `app.js`, `public.js`, `reports.js`,
  `searchselect.js`.
- `searchselect.js` exports a vanilla `SearchSelect(host, {multiple, placeholder})`
  picker (`setOptions`, `getValue`, `setValue`, `labelFor`) modelled on select2.
  It is plain DOM on purpose so callers can fill it after an async fetch; the
  loan process page uses one single-select for the student and one multi-select
  for books.
- Book covers are uploaded as multipart `coverImage` and stored under the current
  tenant's `uploads/covers/`; the DB stores the relative path and the app serves it
  at `/uploads/covers/...` from that tenant's upload dir.
- Dates are stored as TEXT: `YYYY-MM-DD` for date-only columns, RFC3339 UTC for
  timestamps. SQLite `date()`/`julianday()` work on both.

## Business rules

- `available_stock = books.stock − count(loans where status = 'active')` (derived, no decrement)
- Borrow: blocked when a student already has `max_borrow` active loans, or the book has no available copies
- A student may not hold two active loans of the same book: a book already out
  to them, or the same book listed twice in one request, is rejected (the rule
  applies to `status = 'active'` only, so a returned book can be borrowed again)
- A single request may borrow several books (`bookIds[]`); the limit check is
  `active + requested > max_borrow` and the whole request is rejected atomically
  if any book is short on copies (no partial loans)
- Loan duration: `due_date = today + loan_days`
- Return: a fine of `days_overdue × fine_per_day` is created only when returned after the due date
- Extend: allowed while `extension_count < max_extension` and no other active loan exists on the same book
- Rules are read from the `settings` table: `max_borrow` (3), `loan_days` (7),
  `fine_per_day` (500), `max_extension` (1)
- `loans.status` values: `active`, `returned`. `overdue` is always computed
  (`status = 'active' AND due_date < today`), never stored.
- Borrow and return run inside a transaction (`BEGIN IMMEDIATE` via the DSN) so
  the availability check and the write are atomic.

## Gotchas

- CGO must be enabled (`CGO_ENABLED=1`) and a C compiler available to build
  `mattn/go-sqlite3`.
- The SQLite connection pool is limited to one connection (`SetMaxOpenConns(1)`)
  to avoid "database is locked"; do not open parallel writers.
- Foreign keys are enforced (`PRAGMA foreign_keys=ON`); deleting a category
  cascades to its books, and deleting a book cascades to its loans and fines.
- Migrations are versioned and recorded in `schema_migrations`; add new steps to
  the `migrations` slice in `internal/database/migrations.go`.
- Seeds only run when creating the seed template / provisioning a tenant — never
  on runtime open. A cleared tenant must stay empty; do NOT call `SeedIfEmpty`
  when opening a tenant runtime.
- Tenant isolation is physical: one SQLite file + uploads dir per tenant. The
  control DB only holds tenant metadata, domains, platform admins and platform
  tokens — never business data. Do not introduce shared business tables across
  tenants.
- `tenant.Manager` caches host→tenant and tenant→runtime. After create/update/
  domain changes the host cache must be invalidated; reset/clear must close and
  evict the cached runtime before touching DB files (including `-wal`/`-shm`).
- The frozen seed template (`SEED_DIR`) is snapshotted read-only from legacy
  `DB_PATH`/`UPLOAD_DIR` on first boot (via `VACUUM INTO`) and must never be
  mutated by tenant requests.
- Control DB schema changes go through the versioned `controlMigrations` slice in
  `internal/tenant/manager.go` (`control_migrations` table); do not edit tables
  ad hoc. Tenant domains now store automation metadata (status, managed_by, zone,
  record IDs, DNS instructions, cert status) — `Tenant.Domains` is `[]Domain`.
- Domain automation lives in `internal/domain`: Cloudflare API token + Fly API
  token come from env/Fly secrets and are never stored in DB or returned by the
  API. Internal subdomains (`*.<TENANT_BASE_DOMAIN>`) rely on the shared wildcard
  cert; custom domains get their own Cloudflare records + Fly cert when the zone
  is accessible, otherwise DNS instructions are stored for manual setup. Never
  add a tenant domain equal to a `PLATFORM_DOMAINS` host or the base-domain apex
  (`ErrReservedDomain`). `setup-domain` / `/api/platform/domains/setup` provisions
  both the apex and wildcard DNS records and certificates.
- Public endpoints live under `/api/public/*` and must not leak unpublished
  content (drafts, unapproved literary works, out-of-stock books in the catalogue).
- Page views are recorded by a frontend beacon (`POST /api/page-visits`), not by
  the server, because the page HTML request carries no bearer token.
- Settings content is stored as text in the `settings` table: `sop_content` and
  `about_content` are pseudo-Markdown parsed by `internal/content`,
  `organization_content` is an indentation-based chart (`Jabatan | Nama`) parsed
  by the same package with `organization_signature` as its signature block, and
  `faq_content` is a JSON string.

## Tests

Tests live in `internal/router/*_test.go` (HTTP-level, via `httptest`),
`internal/tenant/*_test.go`, and `internal/database/*_test.go`. Each router test
builds a fresh tenant manager (temp control DB, seed dir, tenants dir, default
tenant on `example.com`) and exercises the full route table; tenant isolation
tests create a second tenant and use different `Host` headers. Run with
`go test ./...`.
