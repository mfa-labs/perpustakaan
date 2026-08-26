# PRD — Sistem Perpustakaan Sekolah SMP

## Overview

Sistem informasi perpustakaan berbasis web untuk sekolah SMP. Terdiri dari dua bagian:

1. **Situs Publik** — katalog buku, profil perpustakaan, informasi umum (akses publik)
2. **Sistem Manajemen** — panel admin dan pustakawan untuk mengelola seluruh operasional perpustakaan

## Users & Roles

### Siswa

- Login via NISN + password
- Cari dan lihat katalog buku
- Pinjam dan kembalikan buku (via pustakawan)
- Lihat status peminjaman dan denda

### Pustakawan

- Kelola data buku (CRUD)
- Proses peminjaman dan pengembalian
- Kelola denda
- Lihat dashboard dan laporan

### Admin

- Full access ke seluruh fitur
- Kelola akun pustakawan dan siswa
- Pengaturan sistem (batas peminjaman, denda, dll.)
- Lihat semua laporan

## Book Management

### Data Buku

| Field          | Wajib | Keterangan               |
| -------------- | ----- | ------------------------ |
| Judul          | Ya    | -                        |
| Pengarang      | Ya    | -                        |
| Penerbit       | Ya    | -                        |
| Tahun Terbit   | Ya    | -                        |
| ISBN           | Ya    | Unik                     |
| Edisi          | Tidak | -                        |
| Bahasa         | Ya    | Default: Indonesia       |
| Jumlah Halaman | Tidak | -                        |
| Cover          | Tidak | Upload gambar            |
| Sinopsis       | Tidak | Text panjang             |
| Stok           | Ya    | Jumlah fisik buku        |
| Kategori       | Ya    | Relasi ke tabel kategori |

### Kategori

Pengelompokan buku: Fiksi, Non-Fiksi, Sains, Sejarah, Matematika, Bahasa, Agama, Seni, dll.

Pustakawan dapat menambah/mengubah/hapus kategori.

## Borrowing Rules

| Aturan                    | Nilai                                      |
| ------------------------- | ------------------------------------------ |
| Maks peminjaman per siswa | 3 buku                                     |
| Durasi peminjaman         | 7 hari                                     |
| Perpanjangan              | 1x, tambah 7 hari (jika tidak ada antrian) |
| Denda keterlambatan       | Rp 500/hari/buku                           |
| Grace period              | Tidak ada                                  |
| Reservasi                 | Tidak tersedia                             |

### Alur Peminjaman

1. Siswa datang ke pustakawan dengan buku yang dipilih
2. Pustakawan cari data siswa via NISN
3. Sistem cek apakah siswa masih dalam batas pinjam (max 3)
4. Pustakawan proses peminjaman, sistem catat tanggal kembali (7 hari)
5. Siswa terima buku

### Alur Pengembalian

1. Siswa kembalikan buku ke pustakawan
2. Pustakawan scan/lookup peminjaman aktif siswa
3. Sistem cek keterlambatan, hitung denda jika ada
4. Pustakawan konfirmasi pengembalian
5. Stok buku bertambah otomatis

### Perpanjangan

1. Siswa minta perpanjangan (sebelum jatuh tempo)
2. Sistem cek apakah ada antrian/reservasi untuk buku tersebut
3. Jika tidak ada antrian, perpanjangan disetujui (+7 hari)
4. Jika ada antrian, perpanjaman ditolak

## Dashboard

### Pustakawan

- Jumlah total buku
- Jumlah siswa aktif
- Peminjaman aktif saat ini
- Denda belum dibayar
- Peminjaman hari ini
- Buku terlambat dikembalikan
- Buku paling sering dipinjam
- Kunjungan hari ini

### Admin

- Semua fitur pustakawan
- Jumlah pustakawan aktif
- Statistik peminjaman mingguan/bulanan
- Grafik tren peminjaman

## Reports

Pustakawan dan admin dapat mengunduh laporan dalam format PDF/Excel:

1. **Laporan Peminjaman** — daftar peminjaman aktif, histori per siswa
2. **Laporan Pengembalian** — daftar pengembalian hari ini/minggu ini
3. **Laporan Denda** — daftar siswa dengan denda belum bayar
4. **Laporan Inventaris** — daftar buku lengkap, stok, buku paling sering dipinjam

## Buku Tamu

Fitur pencatatan kunjungan dan saran perpustakaan.

### Log Kunjungan

| Field        | Keterangan                               |
| ------------ | ---------------------------------------- |
| Nama         | Wajib, input manual atau dari akun siswa |
| Waktu Masuk  | Otomatis saat submit                     |
| Waktu Keluar | Otomatis saat checkout (opsional)        |
| Keterangan   | Catatan tambahan (opsional)              |

- Siswa/pengunjung isi buku tamu saat masuk perpustakaan
- Bisa checkout saat keluar (opsional)
- Pustakawan dapat melihat daftar kunjungan harian

### Buku Saran

| Field         | Keterangan                   |
| ------------- | ---------------------------- |
| Nama          | Wajib                        |
| Kelas/Sekolah | Opsional                     |
| Jenis         | Saran / Kritik / Testimonial |
| Pesan         | Wajib, text panjang          |

- Pengunjung isi saran/kritik/testimonial
- Pustakawan dapat melihat dan membalas saran
- Ditampilkan di halaman publik (opsional, bisa di-moderasi dulu)

## Public Website

Situs informasi perpustakaan yang dapat diakses tanpa login:

- **Beranda** — profil perpustakaan, jam buka, kontak
- **Katalog Buku** — pencarian dan filter buku berdasarkan judul, pengarang, kategori
- **Detail Buku** — sinopsis, informasi lengkap buku
- **Buku Tamu** — form kunjungan dan saran/kritik/testimonial
- **Berita/Pengumuman** — pengumuman dari perpustakaan (opsional, fitur masa depan)

## Tech Stack

- **Backend**: Laravel 10 / PHP 8.1
- **Frontend**: Livewire + Blade
- **Database**: MySQL
- **Auth**: NISN + password (Siswa), email + password (Pustakawan/Admin)
- **API Token**: Sanctum untuk API auth

## Out of Scope (v1)

- Notifikasi email/WhatsApp
- Cetak kartu peminjaman
- Reservasi buku
- Integrasi dengan sistem sekolah lain
- Multi-cabang perpustakaan
