<?php

namespace Database\Seeders;

use App\Models\Announcement;
use App\Models\Book;
use App\Models\Category;
use App\Models\LiteraryWork;
use App\Models\Setting;
use App\Models\User;
use Illuminate\Database\Seeder;
use Illuminate\Support\Facades\Hash;

class DatabaseSeeder extends Seeder
{
    public function run(): void
    {
        // Admin
        User::create([
            'name' => 'Admin Utama',
            'email' => 'admin@perpus.sch.id',
            'password' => Hash::make('password'),
            'role' => 'admin',
        ]);

        // Pustakawan
        User::create([
            'name' => 'Pustakawan Satu',
            'email' => 'pustakawan@perpus.sch.id',
            'password' => Hash::make('password'),
            'role' => 'pustakawan',
        ]);

        // Siswa
        User::create([
            'nisn' => '0081234001',
            'name' => 'Ahmad Fadhil',
            'email' => 'ahmad@siswa.sch.id',
            'password' => Hash::make('password'),
            'role' => 'siswa',
        ]);

        User::create([
            'nisn' => '0081234002',
            'name' => 'Siti Nurhaliza',
            'email' => 'siti@siswa.sch.id',
            'password' => Hash::make('password'),
            'role' => 'siswa',
        ]);

        // Kategori
        $fiksi = Category::create(['name' => 'Fiksi', 'slug' => 'fiksi', 'description' => 'Novel, cerpen, dan karya fiksi lainnya']);
        $nonfiksi = Category::create(['name' => 'Non-Fiksi', 'slug' => 'non-fiksi', 'description' => 'Buku informatif dan edukatif']);
        $sains = Category::create(['name' => 'Sains', 'slug' => 'sains', 'description' => 'Buku sains dan teknologi']);
        $sejarah = Category::create(['name' => 'Sejarah', 'slug' => 'sejarah', 'description' => 'Buku sejarah dan biografi']);
        $matematika = Category::create(['name' => 'Matematika', 'slug' => 'matematika', 'description' => 'Buku pelajaran matematika']);
        Category::create(['name' => 'Bahasa', 'slug' => 'bahasa', 'description' => 'Buku bahasa Indonesia dan asing']);
        Category::create(['name' => 'Agama', 'slug' => 'agama', 'description' => 'Buku keagamaan']);
        Category::create(['name' => 'Seni', 'slug' => 'seni', 'description' => 'Buku seni dan budaya']);

        // Buku contoh
        $books = [
            ['category_id' => $fiksi->id, 'title' => 'Laskar Pelangi', 'author' => 'Andrea Hirata', 'publisher' => 'Bentang Pustaka', 'year' => 2005, 'isbn' => '978-979-3062-79-2', 'stock' => 3, 'synopsis' => 'Kisah perjuangan belajar anak-anak di Belitong'],
            ['category_id' => $fiksi->id, 'title' => 'Bumi Manusia', 'author' => 'Pramoedya Ananta Toer', 'publisher' => 'Gramedia', 'year' => 1980, 'isbn' => '978-602-291-100-1', 'stock' => 2, 'synopsis' => 'Roman pertama tetralogi Buru'],
            ['category_id' => $nonfiksi->id, 'title' => 'Bumi', 'author' => 'Tere Liye', 'publisher' => 'Gramedia', 'year' => 2014, 'isbn' => '978-602-03-0680-4', 'stock' => 4, 'synopsis' => 'Petualangan Raib dan kawan-kawan ke dimensi lain'],
            ['category_id' => $sains->id, 'title' => 'Kamus Sains', 'author' => 'Tim Literasi', 'publisher' => 'Erlangga', 'year' => 2018, 'isbn' => '978-602-290-123-4', 'stock' => 5, 'synopsis' => 'Kamus istilah sains lengkap untuk siswa SMP'],
            ['category_id' => $sejarah->id, 'title' => 'Sejarah Nusantara', 'author' => 'Tim Historia', 'publisher' => 'BIP', 'year' => 2020, 'isbn' => '978-602-291-567-8', 'stock' => 2, 'synopsis' => 'Ringkasan sejarah Indonesia dari kerajaan hingga kemerdekaan'],
            ['category_id' => $matematika->id, 'title' => 'Matematika Kelas VII', 'author' => 'Yulianti', 'publisher' => 'Erlangga', 'year' => 2021, 'isbn' => '978-602-290-789-0', 'stock' => 6, 'synopsis' => 'Buku pelajaran matematika kelas 7 SMP Kurikulum Merdeka'],
        ];

        foreach ($books as $book) {
            Book::create($book);
        }

        // Settings default
        Setting::create(['key' => 'max_borrow', 'value' => '3']);
        Setting::create(['key' => 'loan_days', 'value' => '7']);
        Setting::create(['key' => 'fine_per_day', 'value' => '500']);
        Setting::create(['key' => 'max_extension', 'value' => '1']);

        // Settings identitas
        Setting::create(['key' => 'school_name', 'value' => 'SMP Negeri 1 Jakarta']);
        Setting::create(['key' => 'library_name', 'value' => 'Perpustakaan Pustaka Jaya']);
        Setting::create(['key' => 'address', 'value' => 'Jl. Pendidikan No. 123, Jakarta Selatan']);
        Setting::create(['key' => 'phone', 'value' => '(021) 1234-5678']);
        Setting::create(['key' => 'email', 'value' => 'perpustakaan@smpn1jakarta.sch.id']);
        Setting::create(['key' => 'opening_hours_weekday', 'value' => '07.00 - 15.00']);
        Setting::create(['key' => 'opening_hours_saturday', 'value' => '07.00 - 12.00']);

        // Settings konten halaman
        Setting::create(['key' => 'sop_content', 'value' => '## Tata Tertib Perpustakaan

### Peminjaman Buku
1. Peminjaman buku hanya dapat dilakukan oleh siswa yang terdaftar sebagai anggota perpustakaan.
2. Setiap siswa diperbolehkan meminjam maksimal **3 buku** dalam satu waktu.
3. Masa peminjaman buku adalah **7 hari** (satu minggu) sejak tanggal peminjaman.
4. Peminjaman harus dilakukan secara langsung di perpustakaan dengan menunjukkan kartu anggota.
5. Siswa wajib mengisi formulir peminjaman yang disediakan.

### Pengembalian Buku
1. Buku harus dikembalikan tepat waktu sesuai dengan tanggal jatuh tempo.
2. Pengembalian dilakukan di meja petugas perpustakaan.
3. Petugas akan memeriksa kondisi buku sebelum menerima pengembalian.
4. Buku yang rusak atau hilang harus diganti sesuai dengan ketentuan yang berlaku.

### Perpanjangan Peminjaman
1. Perpanjangan peminjaman hanya dapat dilakukan **1 kali** untuk setiap buku.
2. Perpanjangan hanya dapat dilakukan jika tidak ada pemesan (antrian) untuk buku tersebut.
3. Perpanjangan harus dilakukan sebelum tanggal jatuh tempo.

### Denda
1. Denda keterlambatan pengembalian adalah **Rp 500 per hari per buku**.
2. Denda wajib dibayar lunas sebelum siswa dapat meminjam buku kembali.
3. Pembayaran denda dapat dilakukan di perpustakaan.

### Tata Tertib di Perpustakaan
1. Menjaga kebersihan dan ketenangan di dalam perpustakaan.
2. Dilarang makan dan minum di dalam ruang perpustakaan.
3. Mengembalikan buku pada tempat yang telah disediakan setelah selesai membaca.
4. Bertanggung jawab atas buku yang dipinjam.

### Jam Operasional
- Senin - Jumat: 07.00 - 15.00
- Sabtu: 07.00 - 12.00
- Hari Libur Nasional: Tutup']);

        Setting::create(['key' => 'about_content', 'value' => '## Tentang Perpustakaan Pustaka Jaya

### Visi
Menjadi pusat literasi yang inspiratif dan inklusif bagi seluruh warga sekolah.

### Misi
1. Menyediakan akses luas terhadap bahan bacaan berkualitas.
2. Membudayakan gemar membaca di kalangan siswa.
3. Mendukung kegiatan belajar mengajar dengan sumber daya informasi yang memadai.
4. Mengembangkan keterampilan literasi informasi siswa.

### Sejarah
Perpustakaan Pustaka Jaya didirikan pada tahun 2005 dan telah melayani ribuan siswa selama hampir dua dekade. Dengan koleksi lebih dari 500 buku, perpustakaan ini terus berkembang menjadi pusat sumber belajar utama di sekolah.

### Faktory Perpustakaan
- **Ruang Baca Utama** — area baca dengan 50 kursi dan meja belajar
- **Ruang Komputer** — akses komputer untuk pencarian katalog digital
- **Ruang Anak** — area khusus untuk siswa kelas VII dengan bacaan ringan
- **Ruang Kelompok** — ruang diskusi untuk 8-10 orang
- **Area Pameran** — pameran buku dan karya siswa

### Koleksi
- **Fiksi**: Novel, cerpen, puisi, dan drama
- **Non-Fiksi**: Ensiklopedia, kamus, buku referensi
- **Sains & Teknologi**: Buku sains, komputer, dan matematika
- **Sejarah & Sosial**: Sejarah, geografi, dan ilmu sosial
- **Agama & Budaya**: Buku keagamaan dan seni budaya
- **Bahasa**: Buku bahasa Indonesia dan bahasa asing

### Staf Perpustakaan
- **Kepala Perpustakaan**: Ibu Sri Wahyuni, S.Pd.
- **Pustakawan**: Bapak Ahmad Ridwan, S.I.Kom.
- **Asisten Pustakawan**: Ibu Dewi Lestari, A.Md.

### Kontak
- **Telepon**: (021) 1234-5678
- **Email**: perpustakaan@smpn1jakarta.sch.id
- **Alamat**: Jl. Pendidikan No. 123, Jakarta Selatan']);

        Setting::create(['key' => 'faq_content', 'value' => json_encode([
            ['question' => 'Bagaimana cara menjadi anggota perpustakaan?', 'answer' => 'Datang ke perpustakaan dengan membawa kartu pelajar. Petugas akan mendaftarkan kamu sebagai anggota. Tidak dipungut biaya.'],
            ['question' => 'Berapa banyak buku yang boleh dipinjam?', 'answer' => 'Setiap siswa boleh meminjam maksimal 3 buku dalam satu waktu.'],
            ['question' => 'Berapa lama masa peminjaman?', 'answer' => 'Masa peminjaman adalah 7 hari (satu minggu) sejak tanggal peminjaman.'],
            ['question' => 'Apakah bisa memperpanjang peminjaman?', 'answer' => 'Bisa, 1 kali perpanjangan untuk setiap buku selama masih ada stok dan tidak ada yang mengantri. Perpanjangan harus dilakukan sebelum tanggal jatuh tempo.'],
            ['question' => 'Berapa denda keterlambatan?', 'answer' => 'Denda keterlambatan adalah Rp 500 per hari per buku. Denda wajib dibayar lunas sebelum siswa dapat meminjam buku kembali.'],
            ['question' => 'Apakah buku yang rusak harus diganti?', 'answer' => 'Ya, buku yang rusak atau hilang harus diganti sesuai dengan kebijakan sekolah.'],
            ['question' => 'Jam berapa perpustakaan buka?', 'answer' => 'Senin - Jumat: 07.00 - 15.00. Sabtu: 07.00 - 12.00. Hari Libur Nasional: Tutup.'],
            ['question' => 'Apakah ada akses internet di perpustakaan?', 'answer' => 'Ya, tersedia akses Wi-Fi dan komputer untuk pencarian katalog digital.'],
            ['question' => 'Bagaimana cara mencari buku?', 'answer' => 'Gunakan fitur Katalog di website ini atau datang ke perpustakaan dan gunakan komputer katalog.'],
            ['question' => 'Bagaimana jika buku yang ingin dipinjam sedang tidak ada?', 'answer' => 'Kamu bisa meminta petugas untuk mendaftarkan antrian. Ketika buku dikembalikan, kamu akan dihubungi.'],
        ])]);

        // Pengumuman contoh
        Announcement::create([
            'title' => 'Jadwal Libur Semester Ganjil 2026',
            'content' => 'Perpustakaan akan tutup selama masa libur semester dari tanggal 20 Desember 2026 hingga 2 Januari 2027. Pengembalian buku yang jatuh tempo selama masa libur akan dianggap tidak terlambat.',
            'is_published' => true,
            'published_at' => now(),
        ]);

        Announcement::create([
            'title' => 'Pameran Buku Bulan Maret',
            'content' => 'Perpustakaan akan mengadakan pameran buku dari tanggal 1-15 Maret 2026. Ada diskon spesial untuk pembelian buku dari penerbit mitra. Selamat datang!',
            'is_published' => true,
            'published_at' => now(),
        ]);

        // Karya Siswa
        $siswa1 = User::where('nisn', '0081234001')->first();
        $siswa2 = User::where('nisn', '0081234002')->first();

        LiteraryWork::create([
            'user_id' => $siswa1?->id,
            'title' => 'Mimpi di Atas Awan',
            'author_name' => 'Ahmad Fadhil',
            'author_class' => 'IX A',
            'category' => 'cerpen',
            'content' => 'Di sebuah desa kecil di kaki gunung, hiduplah seorang anak laki-laki bernama Raka. Ia memiliki mimpi yang begitu besar: suatu hari ia akan terbang di atas awan.

Setiap pagi, Raka bangun sebelum matahari terbit. Ia naik ke bukit di belakang rumahnya dan memandang langit. "Suatu hari nanti," bisiknya, "aku akan naik ke sana."

Ayahnya adalah petani sederhana yang tidak pernah bermimpi terlalu tinggi. "Mimpi itu gratis, Nak," kata ayahnya suatu sore. "Tapi jangan lupa makan juga."

Ibu Raka selalu mendukung. "Mimpi yang indah itu harus diiringi usaha yang nyata," katanya sambil menyodorkan segelas teh hangat.

Raka tidak hanya bermimpi. Setiap hari setelah pulang sekolah, ia membaca buku-buku tentang penerbangan. Ia belajar tentang pesawat terbang, balon udara, bahkan roket. Perpustakaan sekolah menjadi tempat favoritnya.

"Gimana kalau kamu bikin pesawat dari kertas?" usul Budi, sahabatnya.

Mereka berdua menghabiskan berjam-jam melipat kertas, menempelkan sayap, dan menciptakan desain pesawat imajiner. Dari kertas menjadi triplek, dari triplek menjadi replika kecil.

Suatu ketika, guru fisika mereka, Pak Hendra, melihat hasil karya Raka. "Ini bagus sekali! Kamu punya bakat engineering, Raka."

Pak Hendra meminjamkan Raka buku tentang aerodinamika. Raka membacanya berulang kali sampai paham setiap istilah. "Jika aku paham cara kerja sayap, aku bisa membuat mimpi jadi kenyataan," gumamnya.

Malam itu, Raka menatap bintang-bintang dari jendela kamarnya. Ia tahu perjalanan masih panjang. Tapi satu hal yang pasti: mimpi yang diiringi usaha tidak akan pernah mati.

Dan suatu hari nanti, Raka akan terbang.

---', 'excerpt' => 'Cerita tentang Raka, anak desa yang bermimpi terbang di atas awan dan belajar tentang penerbangan dari perpustakaan.', 'is_approved' => true, 'is_featured' => true, 'published_at' => now()->subDays(5)]);

        LiteraryWork::create([
            'user_id' => $siswa2?->id,
            'title' => 'Pagi yang Berbeda',
            'author_name' => 'Siti Nurhaliza',
            'author_class' => 'IX B',
            'category' => 'puisi',
            'content' => 'Pagi ini terasa berbeda
Bukan karena mentari bersinar terlalu terang
Bukan karena angin bertiup terlalu kencang
Tapi karena ada sesuatu yang berubah di dalam diriku

Matahari naik perlahan
Mewarnai langit dengan jingga keemasan
Seperti pensil raksasa
Menggambar harapan di atas kanvas cakrawala

Aku berdiri di balkon
Merasakan sejuknya udara pagi
Setiap tarikan napas
Membawa mimpi yang semakin dekat

Hari ini aku akan melakukan sesuatu yang berbeda
Bukan hanya menjalani rutinitas yang sama
Tapi menciptakan cerita baru
Yang layak untuk dikenang

Pagi yang berbeda
Adalah awal dari perubahan
Dan perubahan dimulai
Dari satu langkah kecil yang berani

---', 'excerpt' => 'Puisi tentang keberanian memulai perubahan dari langkah kecil di pagi hari.', 'is_approved' => true, 'is_featured' => true, 'published_at' => now()->subDays(3)]);

        LiteraryWork::create([
            'user_id' => $siswa1?->id,
            'title' => 'Membaca untuk Masa Depan',
            'author_name' => 'Ahmad Fadhil',
            'author_class' => 'IX A',
            'category' => 'esai',
            'content' => '## Membaca untuk Masa Depan

Di era digital yang serba cepat ini, membaca buku sering dianggap kuno. Banyak lebih memilih scroll media sosial daripada membuka halaman buku. Padahal, membaca adalah salah satu investasi terbaik untuk masa depan.

### Mengapa Membaca Penting?

Membaca bukan sekadar menghabiskan waktu. Membaca adalah proses berpikir yang melatih otak kita. Ketika membaca, otak kita memproses informasi, membuat koneksi, dan mengembangkan imajinasi.

Menurut penelitian, orang yang rajin membaca memiliki kosakata yang lebih luas, kemampuan berpikir kritis yang lebih baik, dan daya ingat yang lebih kuat. Dalam konteks pendidikan, membaca adalah fondasi dari semua mata pelajaran.

### Tantangan di Era Digital

Tantangan terbesar saat ini adalah distraksi. Ponsel pintar memberikan informasi instan yang membuat kita malas membaca panjang. Namun, informasi singkat dari media sosial tidak bisa menggantikan kedalaman pengetahuan dari buku.

### Solusi: Jadikan Membaca sebagai Kebiasaan

1. **Mulai dari yang kecil** — baca 10 halaman sehari
2. **Pilih buku yang disukai** — jangan paksa membaca buku yang membosankan
3. **Manfaatkan perpustakaan** — gratis dan koleksinya lengkap
4. **Baca sebelum tidur** — biasakan membaca sebagai rutinitas malam
5. **Diskusikan buku** — berbagi pemahaman memperdalam pengalaman membaca

### Kesimpulan

Membaca adalah jendela dunia. Dengan membaca, kita bisa belajar dari pengalaman orang lain, memahami perspektif yang berbeda, dan mempersiapkan diri untuk masa depan. Mari jadikan membaca sebagai bagian dari kehidupan kita sehari-hari.', 'excerpt' => 'Esai tentang pentingnya membaca buku di era digital dan tips menjadikan membaca sebagai kebiasaan.', 'is_approved' => true, 'is_featured' => false, 'published_at' => now()->subDays(7)]);

        LiteraryWork::create([
            'user_id' => $siswa2?->id,
            'title' => 'Review: Laskar Pelangi',
            'author_name' => 'Siti Nurhaliza',
            'author_class' => 'IX B',
            'category' => 'review_buku',
            'content' => '## Review: Laskar Pelangi by Andrea Hirata

### Ringkasan
Laskar Pelangi menceritakan kisah 10 anak di Belitong yang berjuang untuk mendapatkan pendidikan yang layak. Dengan latar belakang sekolah yang hampir ditutup dan guru yang luar biasa bernama Bu Mus, mereka membuktikan bahwa keterbatasan bukanlah penghalang untuk meraih mimpi.

### Yang Saya Suka
- **Karakter yang kuat** — setiap karakter memiliki cerita yang unik dan memorable
- **Humor yang cerdas** — tawa yang muncul dari situasi yang sebenarnya menyentuh hati
- **Pesan moral yang dalam** — tentang kegigihan, persahabatan, dan pentingnya pendidikan
- **Latar yang indah** — deskripsi Belitong yang begitu vivid sampai saya merasa ada di sana

### Yang Kurang Suka
- Beberapa bagian terasa lambat di tengah cerita
- Terkadang terlalu idealis

### Kesimpulan
Laskar Pelangi adalah buku yang wajib dibaca oleh semua siswa Indonesia. Buku ini mengajarkan bahwa mimpi tidak boleh padam meskipun hidup dalam keterbatasan. Rating: 4.5/5', 'excerpt' => 'Review novel Laskar Pelangi karya Andrea Hirata — kisah inspiratif anak-anak Belitong yang berjuang meraih mimpi.', 'is_approved' => true, 'is_featured' => true, 'published_at' => now()->subDays(2)]);

        LiteraryWork::create([
            'user_id' => $siswa1?->id,
            'title' => 'Pentingnya Literasi di Sekolah',
            'author_name' => 'Ahmad Fadhil',
            'author_class' => 'IX A',
            'category' => 'artikel',
            'content' => '## Pentingnya Literasi di Sekolah

Literasi bukan sekadar bisa membaca dan menulis. Dalam konteks modern, literasi mencakup kemampuan untuk memahami, menganalisis, dan menggunakan informasi dari berbagai sumber. Di sekolah, literasi adalah fondasi dari semua pembelajaran.

### Apa Itu Literasi?

Secara sederhana, literasi adalah kemampuan membaca dan menulis. Namun, dalam perkembangannya, literasi memiliki makna yang lebih luas:

- **Literasi membaca**: Memahami teks tertulis
- **Literasi numerasi**: Memahami dan menggunakan angka
- **Literasi digital**: Menggunakan teknologi informasi secara efektif
- **Literasi informasi**: Mencari, mengevaluasi, dan menggunakan informasi

### Mengapa Literasi Penting di Sekolah?

1. **Fondasi Pembelajaran** — Semua mata pelajaran membutuhkan kemampuan membaca dan memahami
2. **Berpikir Kritis** — Literasi melatih siswa untuk tidak mudah menerima informasi
3. **Kreativitas** — Membaca memperluas imajinasi dan wawasan
4. **Persiapan Masa Depan** — Dunia kerja membutuhkan tenaga yang literat

### Cara Meningkatkan Literasi di Sekolah

- **Perpustakaan yang menarik** — sediakan buku-buku yang relevan dan menarik bagi siswa
- **Program membaca** — luangkan waktu 15-30 menit sehari untuk membaca
- **Diskusi buku** — ajak siswa mendiskusikan buku yang dibaca
- **Menulis karya** — beri kesempatan siswa menulis cerpen, puisi, atau artikel
- **Literasi digital** — ajarkan cara mencari informasi yang credible di internet

### Kesimpulan

Investasi dalam literasi di sekolah adalah investasi untuk masa depan bangsa. Siswa yang literat akan menjadi warga negara yang lebih kritis, kreatif, dan produktif.', 'excerpt' => 'Artikel tentang pentingnya literasi di sekolah dan cara meningkatkannya.', 'is_approved' => true, 'is_featured' => false, 'published_at' => now()->subDays(1)]);

        LiteraryWork::create([
            'user_id' => null,
            'title' => 'Senja di Pantai',
            'author_name' => 'Rina Marlina',
            'author_class' => 'VIII A',
            'category' => 'puisi',
            'content' => 'Senja turun perlahan
Mewarnai langit dengan jingga
Ombak memeluk pantai
Dengan bisikan angin laut

Aku berdiri di tepi pasir
Membiarkan kaki tenggelam
Merasakan setiap butir
Yang tersapu oleh gelombang

Di sini, di antara langit dan laut
Aku menemukan kedamaian
Yang tidak bisa ditemukan
Di tengah hiruk pikuk kota

Senja ini mengajarkan
Bahwa keindahan ada diakhir hari
Dan setiap akhir
Adalah awal yang baru

---', 'excerpt' => 'Puisi tentang keindahan senja di pantai dan kedamaian yang ditemukan di sana.', 'is_approved' => true, 'is_featured' => false, 'published_at' => now()->subDays(10)]);
    }
}
