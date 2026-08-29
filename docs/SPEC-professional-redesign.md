# Spec: Redesign Profesional Website Perpustakaan + Halaman Baru

## Problem Statement

Website perpustakaan saat ini berfungsi tetapi:
1. **Tampilan masih template default** — tidak ada brand identity, navigasi tidak mobile-responsive, banyak inkonsistensi (skor 4/10)
2. **Belum ada halaman informatif penting** — SOP perpustakaan, profil, FAQ, dan pengumuman tidak tersedia
3. **Aturan peminjaman tidak ditampilkan** — pengunjung tidak tahu aturan sebelum meminjam
4. **Jam buka hardcode** — tidak bisa diubah tanpa edit kode

## Solution

### A. Redesign Profesional (Design System)
- Brand identity — palette warna, typography Inter, spacing konsisten
- Mobile-first responsive — hamburger menu, drawer sidebar
- Component library — 9 komponen reusable Blade

### B. Halaman Baru (6 halaman tambahan)
1. **SOP Perpustakaan** — aturan peminjaman, pengembalian, denda, tata tertib
2. **Profil Perpustakaan** — tentang, visi/misi, fasilitas, staf
3. **FAQ** — pertanyaan umum tentang layanan perpustakaan
4. **Pengumuman** — berita/announcement dari perpustakaan
5. **Pengaturan (Admin)** — UI untuk mengelola setting dinamis
6. **Jam Buka Dinamis** — dari database, bukan hardcode

## User Stories

### Design
1. As a public visitor, I want the website to look modern and trustworthy, so that I take the library seriously
2. As a public visitor, I want to navigate easily on mobile, so that I can use the site on my phone
3. As a public visitor, I want consistent spacing and colors, so that the site feels polished
4. As an admin, I want a professional dashboard, so that I feel confident using it daily
5. As an admin, I want active page highlighting in sidebar, so that I know where I am
6. As an admin, I want mobile access to the admin panel, so that I can check things on the go
7. As a student, I want the Pojok Literasi to feel inviting, so that I want to read and submit works

### Halaman Baru
8. As a public visitor, I want to read the library's SOP, so that I know the rules before borrowing
9. As a public visitor, I want to see the library profile, so that I know about the facilities and staff
10. As a public visitor, I want to find answers in FAQ, so that I don't need to ask staff for common questions
11. As a public visitor, I want to see library announcements, so that I know about closures or new books
12. As a public visitor, I want to see accurate opening hours, so that I visit at the right time
13. As an admin, I want to manage library settings from the UI, so that I don't need to edit the database
14. As an admin, I want to post announcements, so that visitors are informed about library news
15. As an admin, I want to edit the SOP page from admin panel, so that I can update rules without code changes

## Implementation Decisions

### Database Changes

**New table: `announcements`**
- `id` — bigint PK
- `title` — string (required)
- `content` — text (required)
- `is_published` — boolean, default: false
- `published_at` — timestamp, nullable
- `created_at` / `updated_at` — timestamps

**New settings (add to `settings` table via seeder):**
- `school_name` — nama sekolah
- `library_name` — nama perpustakaan
- `address` — alamat
- `phone` — telepon
- `email` — email kontak
- `opening_hours_weekday` — jam buka hari kerja (e.g., "07.00 - 15.00")
- `opening_hours_saturday` — jam buka sabtu (e.g., "07.00 - 12.00")
- `sop_content` — konten SOP (longText, markdown/simple HTML)
- `about_content` — konten profil perpustakaan (longText)
- `faq_content` — konten FAQ (longText, JSON atau markdown)

### Approach: CMS-like Static Pages

Untuk SOP, Profil, dan FAQ, kita gunakan **dynamic content dari settings table**:
- Admin mengedit konten melalui halaman Pengaturan
- Halaman publik membaca dari database
- Format: **Markdown** yang di-render ke HTML (menggunakan `Str::markdown()`)

Kelebihan:
- Tuh bukan hardcoded
- Admin bisa update tanpa developer
- Tidak perlu migration baru untuk konten

### Routes Baru

**Public:**
| Route | Komponen | Nama |
|-------|----------|------|
| `/sop` | `PublicPage\Sop` | `public.sop` |
| `/profil` | `PublicPage\Profil` | `public.profil` |
| `/faq` | `PublicPage\Faq` | `public.faq` |
| `/pengumuman` | `PublicPage\Pengumuman` | `public.announcements` |
| `/pengumuman/{id}` | `PublicPage\AnnouncementDetail` | `public.announcement` |

**Admin:**
| Route | Komponen | Nama |
|-------|----------|------|
| `/admin/pengumuman` | `Announcement\AnnouncementList` | `admin.announcements.index` |
| `/admin/pengumuman/create` | `Announcement\AnnouncementForm` | `admin.announcements.create` |
| `/admin/pengumuman/{id}/edit` | `Announcement\AnnouncementForm` | `admin.announcements.edit` |
| `/admin/settings` | `Settings\SettingsPage` | `admin.settings` |

### Livewire Components Baru

**Public:**
- `PublicPage\Sop` — render SOP dari settings
- `PublicPage\Profil` — render profil perpustakaan dari settings
- `PublicPage\Faq` — render FAQ dari settings
- `PublicPage\Pengumuman` — list pengumuman (published only)
- `PublicPage\AnnouncementDetail` — detail satu pengumuman

**Admin:**
- `Announcement\AnnouncementList` — CRUD pengumuman
- `Announcement\AnnouncementForm` — form tambah/edit
- `Settings\SettingsPage` — form pengaturan (school name, hours, SOP content, about content, FAQ content)

### Halaman Redesign (dari spec sebelumnya)

#### Landing Page (welcome.blade.php)
- Hero: gradient `from-blue-600 to-blue-800`, text putih
- Stats: card dengan shadow-md, angka berwarna
- Features: card grid dengan icon
- Karya Unggulan: gradient purple
- Jam Buka: dari database (bukan hardcode)
- Pengumuman terbaru: widget kecil

#### Katalog
- Search: rounded-xl, shadow-sm
- Filter pills
- Cards: rounded-xl, hover:shadow-md

#### Statistik
- Gradient stat cards
- Bar charts dengan rounded bars

#### Pojok Literasi
- Featured section besar
- Card grid consistent

#### Admin Sidebar
- Slate-900 background
- Active state: border-l-4 border-blue-400
- Sections: Menu, Karya Sastra, Pengumuman, Pengaturan
- Mobile drawer

#### Admin Dashboard
- Welcome greeting
- Gradient stat cards

### Reusable Blade Components (9 komponen)

1. `components/ui/card.blade.php`
2. `components/ui/button.blade.php`
3. `components/ui/input.blade.php`
4. `components/ui/select.blade.php`
5. `components/ui/textarea.blade.php`
6. `components/ui/badge.blade.php`
7. `components/ui/stat-card.blade.php`
8. `components/ui/modal.blade.php`
9. `components/ui/empty-state.blade.php`

### Accessibility
- `focus-visible:ring-2 focus-visible:ring-blue-500`
- `aria-label` pada icon buttons
- `aria-current="page"` pada active nav
- Skip-to-content link

## Implementation Phases

### Phase 1: Foundation + Settings (High)
- Layout redesign (public, app, guest)
- Google Fonts Inter
- Tailwind config inline
- Create UI components
- Mobile hamburger menu
- Active page highlighting
- Settings model update + new settings seeder
- Settings admin page

### Phase 2: Halaman Baru (High)
- SOP page (public + admin settings)
- Profil page (public + admin settings)
- FAQ page (public + admin settings)
- Pengumuman (migration, model, admin CRUD, public list + detail)
- Dynamic opening hours (update welcome & footer)

### Phase 3: Public Pages Redesign (High)
- Welcome page (hero gradient, stats, features, pengumuman widget)
- Katalog (search, filter, cards)
- Statistik (gradient cards, charts)
- Pojok Literasi (featured, cards)
- Form pages (consistent styling)
- Detail pages (prose typography)

### Phase 4: Admin Panel Redesign (Medium)
- Sidebar (dark theme, active states, mobile drawer)
- Dashboard (gradient stat cards, greeting)
- List views (consistent table/filter)
- Form views (card wrapper, consistent inputs)
- Delete dead `stats-card.blade.php`

### Phase 5: Polish (Low)
- Focus-visible rings
- Aria attributes
- Loading states
- Empty state illustrations

## Testing Decisions

- Existing 70 tests must continue passing
- Manual browser verification for visual changes
- Test new Livewire components (Announcement CRUD, Settings page)
- Test SOP/Profil/FAQ render from database
- Mobile responsiveness check at 375px, 768px, 1024px, 1280px

## Out of Scope

- Vite build pipeline (Node.js v16)
- Custom logo/image upload
- Dark mode toggle
- Chart library
- PWA / service worker
- Email templates
- Multi-language support

## Further Notes

- SOP, Profil, FAQ menggunakan **Markdown content dari settings table**
- Pengumuman menggunakan **table sendiri** (karena ada published_at, is_published, dan list view)
- Semua halaman baru ada di admin panel untuk pengelolaan
- Settings admin page termasuk WYSIWYG atau textarea biasa untuk markdown
