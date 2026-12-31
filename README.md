# Sistem Perpustakaan Sekolah

Sistem informasi perpustakaan berbasis web untuk sekolah SMP. Dibangun dengan **Go** (standard library `net/http`) + **SQLite**, dengan frontend statis (Alpine.js + Tailwind CSS via CDN) yang memanggil JSON API.

## Multi-Tenant (SaaS)

Aplikasi berjalan sebagai SaaS multi-tenant berbasis domain (`Host`):

- Domain platform (`PLATFORM_DOMAINS`, produksi `su.gradiva.biz.id`) membuka panel platform admin di `/login`.
- Domain utama (`TENANT_BASE_DOMAIN`, produksi `gradiva.biz.id`) menampilkan landing page digital agency (`web/static/agency.html`), bukan tenant. Domain ini tidak bisa diklaim tenant.
- Domain lain di-resolve ke tenant lewat tabel `tenant_domains` di control DB (`CONTROL_DB_PATH`). Host yang tidak terdaftar menghasilkan 404.
- Setiap tenant punya file SQLite sendiri (`TENANTS_DIR/<slug>/perpus.db`) dan folder uploads sendiri (`TENANTS_DIR/<slug>/uploads`) — user, token, buku, pinjaman, pengaturan, dan file tidak pernah dibagi antar tenant.
- Dengan `TENANT_BASE_DOMAIN` diset (produksi `gradiva.biz.id`), setiap tenant otomatis mendapat subdomain `<slug>.gradiva.biz.id`. Custom domain juga didukung.
- Panel `/domains` mengotomatiskan apex `gradiva.biz.id` dan wildcard `*.gradiva.biz.id` (DNS Cloudflare + sertifikat Fly). Menambah custom domain dari panel akan membuat DNS record Cloudflare + sertifikat Fly otomatis bila zone dapat diakses token; jika tidak, panel menampilkan instruksi DNS manual dan tombol refresh status.
- Data lama di `DB_PATH` + `UPLOAD_DIR` di-snapshot sekali menjadi template seed (`SEED_DIR`). Semua tenant baru clone template ini; file lama tidak diubah. Panel platform menyediakan aksi **Reset ke data seed** dan **Kosongkan data tenant**.
- Tenant punya jenis (`kind`): `perpustakaan`, `website_sekolah`, atau `umkm` — disiapkan untuk modul website/CMS berikutnya.
- Dengan begitu token login tenant A tidak berlaku di tenant B, dan `/api/platform/*` hanya tersedia di domain platform.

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

## Menjalankan (Local Dev)

Domain lokal memakai `.test` (bukan localhost):

- Platform admin: `http://su.gradiva.test:8080/login`
- Landing page agency: `http://gradiva.test:8080`
- Default tenant demo: `http://demo.gradiva.test:8080`
- Tenant baru: `http://<slug>.gradiva.test:8080`

```bash
# Prasyarat: Go 1.24+ dan C toolchain (untuk CGO)
go build ./...

# 1) daftarkan domain lokal ke /etc/hosts (butuh sudo;
#    ulangi setelah menambah tenant baru)
./scripts/dev-hosts.sh --write

# 2) jalankan server dev (data terisolasi di data/dev/)
./scripts/dev.sh
```

`scripts/dev.sh` memakai `data/dev/` untuk control DB, seed, tenant DB, dan
uploads sehingga data lain di `data/` tidak tersentuh. Hapus `data/dev/` untuk
reset total. Jika tidak ingin memperbarui `/etc/hosts` setiap menambah tenant,
gunakan dnsmasq dengan `address=/.gradiva.test/127.0.0.1` dan arahkan resolver
domain `gradiva.test` ke 127.0.0.1.

Menjalankan manual (setara script `dev.sh`):

```bash
PLATFORM_DOMAINS=su.gradiva.test \
TENANT_BASE_DOMAIN=gradiva.test \
DEFAULT_DOMAINS=demo.gradiva.test \
DEFAULT_TENANT_SLUG=demo \
PLATFORM_ADMIN_EMAIL=superadmin@gradiva.test \
DB_PATH=data/dev/legacy.db \
UPLOAD_DIR=data/dev/uploads \
CONTROL_DB_PATH=data/dev/control.db \
TENANTS_DIR=data/dev/tenants \
SEED_DIR=data/dev/seed \
go run ./cmd/perpus
```

Data multi-tenant:

- Control DB + akun platform: `data/control.db` (`CONTROL_DB_PATH`)
- Template seed: `data/seed/perpus.db` + `data/seed/uploads` (`SEED_DIR`)
- Data tiap tenant: `data/tenants/<slug>/perpus.db` + `data/tenants/<slug>/uploads` (`TENANTS_DIR`)
- Dev lokal memakai salinan terpisah di `data/dev/`
- `DB_PATH` + `UPLOAD_DIR` lama dipakai sebagai sumber snapshot seed saat pertama kali upgrade

Konfigurasi lewat environment variable (lihat `.env.example`): `PORT`, `DB_PATH`,
`UPLOAD_DIR`, `CONTROL_DB_PATH`, `TENANTS_DIR`, `SEED_DIR`, `PLATFORM_DOMAINS`,
`TENANT_BASE_DOMAIN`, `DEFAULT_DOMAINS`, `DEFAULT_TENANT_SLUG`,
`PLATFORM_ADMIN_EMAIL`, `PLATFORM_ADMIN_PASSWORD`, `CLOUDFLARE_API_TOKEN`,
`CLOUDFLARE_ZONE_ID`, `CLOUDFLARE_API_BASE`, `CLOUDFLARE_PROXIED`,
`FLY_API_TOKEN`, `FLY_APP_NAME`, `FLY_API_BASE`, `TOKEN_TTL`, `REMEMBER_TTL`,
`BCRYPT_COST`.

## Deploy Fly.io + Cloudflare

`fly.toml` sudah mengatur `PLATFORM_DOMAINS=su.gradiva.biz.id` dan
`TENANT_BASE_DOMAIN=gradiva.biz.id` (domain tenant otomatis
`<slug>.gradiva.biz.id`). Langkah deploy:

1. Pastikan volume `/data` ada (mount `perpus_data` di `fly.toml`) dan app hanya
   memakai **1 machine** (semua data tenant ada di volume SQLite).
2. Set secrets:
   ```bash
   fly secrets set \
     PLATFORM_ADMIN_EMAIL=admin@gradiva.biz.id \
     PLATFORM_ADMIN_PASSWORD='ganti-password-kuat' \
     CLOUDFLARE_API_TOKEN='...' \
     CLOUDFLARE_ZONE_ID='zone-id-gradiva.biz.id' \
     FLY_API_TOKEN='...'
   ```
   Token Cloudflare butuh izin **Zone:Read + DNS:Edit** (untuk zone yang ingin
   dikelola otomatis). Token Fly dibuat untuk app ini.
3. Deploy:
   ```bash
   fly deploy
   ```
4. Bootstrap apex `gradiva.biz.id` + wildcard `*.gradiva.biz.id` (DNS Cloudflare + sertifikat Fly):
   ```bash
   fly ssh console -C "/app/perpus setup-domain"
   ```
   Atau jalankan dari lokal dengan env token yang sama:
   `go run ./cmd/perpus setup-domain`. Cek status dengan
   `perpus domain-status`.
5. Buka `https://su.gradiva.biz.id/login`; halaman **Domain** bisa memeriksa
   ulang atau memperbaiki wildcard.
6. Di Cloudflare, gunakan SSL/TLS mode **Full (strict)**. Record challenge
   `_acme-challenge` dan ownership `_fly-ownership` harus DNS-only (panel sudah
   membuatnya DNS-only). Untuk custom domain di zone yang tidak bisa diakses
   token Cloudflare, panel menampilkan instruksi DNS manual yang perlu ditambahkan
   di DNS provider domain tersebut.

## Akun Test

| Role           | Login                    | Password                                         |
| -------------- | ------------------------ | ------------------------------------------------ |
| Platform Admin | superadmin@gradiva.test  | password (ganti via `PLATFORM_ADMIN_PASSWORD`) |
| Admin          | admin@perpus.sch.id      | password                                         |
| Pustakawan     | pustakawan@perpus.sch.id | password                                         |
| Siswa          | NISN: 0081234001         | password                                         |
| Siswa          | NISN: 0081234002         | password                                         |

Akun tenant di atas berasal dari template seed; akun platform admin dibuat sekali
di control DB saat pertama kali dijalankan.

## Perintah Umum

```bash
# Build
go build ./...

# Jalankan server (default dev domain .test, data di data/dev)
./scripts/dev.sh

# Jalankan server dengan env default di data/ (lihat .env.example)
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
├── cmd/perpus/main.go        # Entrypoint (config, tenant manager, serve)
├── internal/
│   ├── config/               # Konfigurasi dari environment
│   ├── database/             # Buka SQLite, migrasi, seeder
│   ├── models/               # Tipe domain + JSON tags
│   ├── store/                # Lapisan akses data (SQL, transaksi)
│   ├── tenant/               # Control plane, resolusi domain, runtime & seed per tenant
│   ├── platform/             # Auth platform admin + API manajemen tenant
│   ├── domain/               # Otomasi DNS Cloudflare + sertifikat Fly
│   ├── auth/                 # bcrypt, token, middleware
│   ├── handlers/             # Handler HTTP per resource
│   ├── router/               # Tabel rute + middleware + dispatch Host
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

Sejak versi multi-tenant, `data/perpus.db` dan `data/uploads` lama tidak lagi
ditulis langsung oleh request; keduanya di-snapshot menjadi template seed di
`data/seed/` dan diturunkan ke tiap tenant di `data/tenants/<slug>/`. Panel
platform bisa mereset tenant ke template seed atau mengosongkan seluruh datanya.

## Lisensi

MIT License
