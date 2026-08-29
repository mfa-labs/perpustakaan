# Sistem Perpustakaan Sekolah

Sistem informasi perpustakaan berbasis web untuk sekolah SMP. Terdiri dari situs publik (katalog, profil, pojok literasi) dan sistem manajemen (admin, pustakawan, siswa).

## Language

### Users

**Siswa**:
Peserta didik yang dapat meminjam dan mengembalikan buku. Login via NISN + password. Memiliki dashboard sendiri untuk melihat peminjaman aktif dan riwayat.
_Avoid_: Member, user, anggota

**Pustakawan**:
Guru atau staf yang mengelola inventaris buku, memproses peminjaman, dan menangani denda.
_Avoid_: Librarian, admin

**Admin**:
Pengguna dengan akses penuh ke seluruh fitur sistem, laporan, dan pengaturan.
_Avoid_: Superuser, owner

### Books

**Buku**:
Karya tulis yang tersedia untuk dipinjam. Memiliki data lengkap (judul, pengarang, penerbit, tahun, ISBN, edisi, bahasa, halaman, cover, sinopsis) dan stok fisik. Dapat diimport massal via CSV.
_Avoid_: Item, product

**Kategori**:
Pengelompokan buku berdasarkan bidang ilmu atau genre. Contoh: Fiksi, Non-Fiksi, Sains, Sejarah, Matematika. Dapat dibuat otomatis saat import CSV.
_Avoid_: Genre, tipe

**Inventaris**:
Keseluruhan koleksi buku yang dimiliki perpustakaan beserta informasi stoknya.
_Avoid_: Stock, collection

**ISBN**:
International Standard Book Number. Identifier unik untuk setiap edisi buku.
_Avoid_: No. buku, kode buku

### Borrowing

**Peminjaman**:
Proses peminjaman buku oleh siswa. Berlangsung 7 hari, maks 3 buku per siswa. Dapat dicari berdasarkan NISN atau nama siswa.
_Avoid_: Borrow, loan

**Perpanjangan**:
Penambahan durasi peminjaman 7 hari. Hanya boleh 1x, jika tidak ada antrian.
_Avoid_: Extend, renew

**Pengembalian**:
Proses pengembalian buku yang telah dipinjam. Dapat tepat waktu atau terlambat.
_Avoid_: Return

**Denda**:
Biaya Rp 500/hari/buku untuk keterlambatan pengembalian. Tidak ada grace period.
_Avoid_: Fine, penalty

### Public Website

**Katalog Publik**:
Halaman publik yang menampilkan daftar buku tanpa login. Bisa dicari berdasarkan judul, pengarang, kategori. Dilengkapi search-select untuk filter kategori.
_Avoid_: Public catalog

**Profil Perpustakaan**:
Informasi umum perpustakaan: visi/misi, sejarah, fasilitas, koleksi, staf, kontak. Dikelola dari admin settings.
_Avoid_: About page

**SOP Perpustakaan**:
Tata tertib perpustakaan dengan sections, accordion, quick info cards, dan table of contents. Dikelola dari admin settings.
_Avoid_: Rules page

**FAQ**:
Pertanyaan umum dengan format JSON dynamic (question-answer pairs). Dikelola dari admin settings.
_Avoid_: Help page

**Pojok Literasi**:
Halaman publik untuk karya sastra siswa (cerpen, puisi, esai, review buku, artikel). Siswa dapat submit karya sendiri.
_Avoid_: Literary corner, writing corner

**Pengumuman**:
Informasi terbaru dari admin. Dapat dipublikasikan atau draft.
_Avoid_: News, announcements

### Buku Tamu

**Log Kunjungan**:
Pencatatan waktu masuk dan keluar pengunjung perpustakaan. Formulir dua tab: Siswa (NISN) dan Non-Anggota (nama+instansi).
_Avoid_: Visitor log, absensi

**Buku Saran**:
Formulir online untuk pengunjung menulis saran, kritik, atau testimonial tentang perpustakaan.
_Avoid_: Guestbook, feedback form

### Settings

**Pengaturan**:
Konfigurasi sistem perpustakaan yang dikelola admin. Termasuk:
- Identitas perpustakaan (nama sekolah, nama perpustakaan, alamat, telepon, email)
- Jam buka (hari kerja dan sabtu)
- Aturan peminjaman (max pinjam, hari pinjam, denda, perpanjangan)
- Konten halaman publik (SOP sebagai Markdown, Profil sebagai Markdown)
- FAQ (dynamic JSON question-answer pairs)
- Konten SOP dan Profil disimpan di `settings` table sebagai Markdown, di-parse oleh komponen publik

### Import

**Import CSV**:
Fitur import massal data buku dan siswa dari file CSV. Alur:
1. Download template CSV
2. Isi data sesuai format
3. Upload file
4. Import diproses, hasil ditampilkan

Template buku: `title, author, publisher, year, isbn, stock, synopsis, category`
Template siswa: `nisn, name, email, password`
