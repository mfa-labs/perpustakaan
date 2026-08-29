# Spec: Landing Page Publik, Statistik Kunjungan & Aktivitas, Pojok Literasi

## Problem Statement

Website perpustakaan saat ini hanya memiliki landing page sederhana tanpa statistik kunjungan web, tanpa halaman statistik aktivitas perpustakaan yang publik, dan tanpa fitur "Pojok Literasi" untuk menampilkan karya siswa. Pengunjung web tidak bisa melihat data kunjungan perpustakaan dan tidak ada wadah untuk publikasi karya siswa.

## Solution

Membangun halaman-halaman baru di website publik perpustakaan:

1. **Landing page yang diperkaya** — tampilan lebih menarik dengan statistik kunjungan web dan kunjungan perpustakaan
2. **Halaman Statistik** — menampilkan data kunjungan web, kunjungan fisik perpustakaan, dan aktivitas peminjaman/buku
3. **Pojok Literasi** — halaman publik untuk menampilkan karya siswa (cerpen, puisi, esai, dll) yang bisa dikelola admin

## User Stories

### Statistik Kunjungan

1. As a public visitor, I want to see total web visits on the landing page, so that I know the library website is active
2. As a public visitor, I want to see total physical library visits, so that I know the library is popular
3. As a public visitor, I want to see today's visit count, so that I know how many people are visiting today
4. As a public visitor, I want to see a weekly visit chart on the statistics page, so that I can see visit trends
5. As a public visitor, I want to see a monthly visit summary, so that I can understand library usage patterns

### Statistik Aktivitas Perpustakaan

6. As a public visitor, I want to see total books in the collection, so that I know the library's size
7. As a public visitor, I want to see total active loans, so that I know the library is being used
8. As a public visitor, I want to see total members/students, so that I know the community size
9. As a public visitor, I want to see books loaned this month, so that I can see recent activity
10. As a public visitor, I want to see most popular book categories, so that I can discover trending topics
11. As a public visitor, I want to see the library's opening hours, so that I know when to visit

### Pojok Literasi

12. As a public visitor, I want to browse student works (cerpen, puisi, esai, review buku), so that I can read creative content
13. As a public visitor, I want to filter works by category (jenis karya), so that I can find specific types of writing
14. As a public visitor, I want to click on a work to read the full content, so that I can enjoy the writing
15. As a public visitor, I want to see the author's name and class for each work, so that I know who wrote it
16. As a public visitor, I want to see a featured/highlighted work on the landing page, so that I am encouraged to explore Pojok Literasi
17. As an admin, I want to manage student works (CRUD), so that I can add/edit/delete published works
18. As an admin, I want to approve student works before they are published, so that I can maintain quality
19. As an admin, I want to feature specific works on the landing page, so that I can highlight the best content
20. As a student (siswa), I want to submit my work through a public form, so that I can share my writing
21. As a student, I want to see my submitted works and their approval status, so that I know if my work is published

### Landing Page Improvements

22. As a public visitor, I want to see a hero section with the library's mission, so that I understand the library's purpose
23. As a public visitor, I want to see quick stats (total buku, anggota, kunjungan) on the landing page, so that I get an overview immediately
24. As a public visitor, I want to see featured student works on the landing page, so that I am drawn to Pojok Literasi
25. As a public visitor, I want to see recent news/announcements, so that I stay informed
26. As a public visitor, I want easy navigation to all public pages (Katalog, Pojok Literasi, Statistik, Buku Tamu), so that I can find what I need

## Implementation Decisions

### Database Changes

**New table: `literary_works`**
- `id` — bigint PK
- `user_id` — FK to users (nullable, for registered students)
- `title` — string (required)
- `author_name` — string (required, for non-registered authors)
- `author_class` — string, nullable (class of the author)
- `category` — enum: cerpen, puisi, esai, review_buku, artikel, lainnya
- `content` — longText (required)
- `excerpt` — text, nullable (short summary for card display)
- `is_approved` — boolean, default: false
- `is_featured` — boolean, default: false
- `published_at` — timestamp, nullable
- `created_at` / `updated_at` — timestamps

**New table: `page_visits`** (for web visit tracking)
- `id` — bigint PK
- `path` — string (page URL)
- `ip_address` — string, nullable
- `user_agent` — string, nullable
- `user_id` — FK to users, nullable (for logged-in users)
- `created_at` — timestamp (used for date grouping)

### New Livewire Components

**Public:**
- `PublicPage\Statistik` — `/statistik` — Halaman statistik kunjungan & aktivitas
- `PublicPage\PojokLiterasi` — `/pojok-literasi` — Daftar karya siswa
- `PublicPage\LiteraryWorkDetail` — `/pojok-literasi/{id}` — Detail karya
- `LiteraryWork\SubmitForm` — `/pojok-literasi/kirim` — Form submit karya siswa

**Admin:**
- `LiteraryWork\LiteraryWorkList` — `/admin/literary-works` — Kelola karya
- `LiteraryWork\LiteraryWorkForm` — `/admin/literary-works/create` & `/admin/literary-works/{id}/edit` — Form tambah/edit

### Middleware

**New middleware: `TrackVisit`**
- Attached to all web routes (except Livewire update/upload endpoints)
- Records each page visit to `page_visits` table
- Captures: path, ip_address, user_agent, user_id (if logged in)
- Does NOT track: Livewire AJAX requests, asset requests, API routes

### Updated Components

- `welcome.blade.php` — Tambah section statistik kunjungan + featured literary works
- `components/layouts/public.blade.php` — Tambah link "Statistik" dan "Pojok Literasi" di navbar
- `DashboardAdmin` — Tambah link ke manajemen karya sastra di sidebar

### Route Plan

**Public (no auth):**
- GET `/statistik` → `PublicPage\Statistik` (name: `public.statistik`)
- GET `/pojok-literasi` → `PublicPage\PojokLiterasi` (name: `public.literary-works`)
- GET `/pojok-literasi/{id}` → `PublicPage\LiteraryWorkDetail` (name: `public.literary-work`)
- GET `/pojok-literasi/kirim` → `LiteraryWork\SubmitForm` (name: `public.literary-work.submit`)

**Admin (auth + role:admin):**
- GET `/admin/literary-works` → `LiteraryWork\LiteraryWorkList` (name: `admin.literary-works.index`)
- GET `/admin/literary-works/create` → `LiteraryWork\LiteraryWorkForm` (name: `admin.literary-works.create`)
- GET `/admin/literary-works/{id}/edit` → `LiteraryWork\LiteraryWorkForm` (name: `admin.literary-works.edit`)

### Statistik Page Data Sources

- **Kunjungan Web** — query `page_visits` table, group by date
- **Kunjungan Perpustakaan** — query `visit_logs` table, group by date
- **Aktivitas Peminjaman** — query `loans` table, group by date
- **Koleksi Buku** — query `books` table, aggregate by category
- **Data di-cache** selama 5 menit untuk performa

### Pojok Literasi — Submission Flow

1. Siswa mengisi form di `/pojok-literasi/kirim` (nama, kelas, judul, jenis, konten)
2. Karya masuk dengan `is_approved = false`
3. Admin melihat di `/admin/literary-works`, approve/reject
4. Jika approved → `is_approved = true`, `published_at = now()`
5. Karya muncul di halaman publik `/pojok-literasi`

## Testing Decisions

- Test web visit tracking middleware records visits correctly
- Test Statistik page renders with correct data
- Test Pojok Literasi page lists approved works only
- Test literary work submission creates record with `is_approved = false`
- Test admin approval flow sets `is_approved = true`
- Test featured works appear on landing page
- Test unapproved works do NOT appear on public pages
- Existing test patterns (Livewire component tests with `RefreshDatabase`) will be followed

## Out of Scope

- Chart/graph visualization (hanya angka stat, tidak pakai chart library)
- Export statistik ke PDF/Excel
- Komentar/like pada karya siswa
- Sistem voting karya terbaik
- Image upload pada karya (hanya teks)
- Real-time visitor counter
- SEO optimization
- Pencarian full-text pada konten karya

## Further Notes

- `page_visits` table bisa tumbuh besar — pertimbangkan cleanup job untuk data > 1 tahun
- Pastikan middleware tidak mem-block Livewire update requests (only track full page loads)
- Karya siswa yang ditampilkan harus sudah approved — double check query scope
- Settings untuk "featured work" bisa ditambahkan via settings table (`featured_work_id`)
