# Sistem Perpustakaan Sekolah

Sistem informasi perpustakaan berbasis web untuk sekolah SMP. Terdiri dari situs publik (katalog, profil) dan sistem manajemen (admin, pustakawan).

## Language

### Users

**Siswa**:
Peserta didik yang dapat meminjam dan mengembalikan buku. Login via NISN + password.
_Avoid_: Member, user, anggota

**Pustakawan**:
Guru atau staf yang mengelola inventaris buku, memproses peminjaman, dan menangani denda.
_Avoid_: Librarian, admin

**Admin**:
Pengguna dengan akses penuh ke seluruh fitur sistem, laporan, dan pengaturan.
_Avoid_: Superuser, owner

### Books

**Buku**:
Karya tulis yang tersedia untuk dipinjam. Memiliki data lengkap (judul, pengarang, penerbit, tahun, ISBN, edisi, bahasa, halaman, cover, sinopsis) dan stok fisik.
_Avoid_: Item, product

**Kategori**:
Pengelompokan buku berdasarkan bidang ilmu atau genre. Contoh: Fiksi, Non-Fiksi, Sains, Sejarah, Matematika.
_Avoid_: Genre, tipe

**Inventaris**:
Keseluruhan koleksi buku yang dimiliki perpustakaan beserta informasi stoknya.
_Avoid_: Stock, collection

**ISBN**:
International Standard Book Number. Identifier unik untuk setiap edisi buku.
_Avoid_: No. buku, kode buku

### Borrowing

**Peminjaman**:
Proses peminjaman buku oleh siswa. Berlangsung 7 hari, maks 3 buku per siswa.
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
Halaman publik yang menampilkan daftar buku tanpa login. Bisa dicari berdasarkan judul, pengarang, kategori.
_Aavoid_: Public catalog

**Profil Perpustakaan**:
Informasi umum perpustakaan: nama, alamat, jam buka, kontak.
_Avoid_: About page

### Buku Tamu

**Log Kunjungan**:
Pencatatan waktu masuk dan keluar pengunjung perpustakaan. Dapat diisi manual atau dari akun siswa.
_Avoid_: Visitor log, absensi

**Buku Saran**:
Formulir online untuk pengunjung menulis saran, kritik, atau testimonial tentang perpustakaan.
_Avoid_: Guestbook, feedback form
