# Import koleksi buku

Script sekali jalan untuk memuat daftar koleksi dari `doc/koleksi-buku/*.pdf`
ke tabel `books` di `data/perpus.db`.

PDF-nya adalah lembar inventaris tercetak tanpa garis tabel, jadi kolom
dipulihkan dari posisi-x baris header tiap halaman (`parse_koleksi.py`).
Angka jumlah halaman dan jumlah eksemplar dicetak sebagai blok terpisah di
bawah tabel judul; nilainya dipakai hanya kalau jumlahnya persis sama dengan
jumlah baris.

## Urutan pemakaian

```bash
cd scripts/import-koleksi

# 1. parse PDF -> review.csv, lalu periksa hasilnya
python3 parse_koleksi.py
#    (kolom: category,title,author,publisher,year,page_count,stock,duplicates)

# 2. lihat dulu apa yang akan ditulis, tanpa mengubah database
python3 import_koleksi.py --dry-run

# 3. jalankan (database otomatis di-backup ke data/perpus.db.bak-<timestamp>)
python3 import_koleksi.py
```

Untuk mengulang dari nol di database yang sudah terisi:

```bash
python3 import_koleksi.py --reset   # menghapus buku di 9 kategori tujuan
                                    # (pinjaman & denda terkait ikut terhapus)
```

## Catatan

- Import tidak idempoten: tanpa `--reset`, script berhenti kalau salah satu
  kategori tujuan sudah berisi buku.
- Semua baris disimpan dengan ISBN kosong (`''`); PDF sumber tidak memuat ISBN.
  Skema mengizinkan ini sejak migration `0002_books_isbn_optional`.
- `year` = 0 untuk sebagian besar buku karena kolom tahun di lembar sumber
  jarang terisi; `page_count` terisi untuk sekitar 43% baris.
- Judul/pengarang/penerbit sebagian bisa "meluber" antar kolom karena teks di
  lapisan PDF sumber memang berdempetan tanpa spasi.
