<?php

namespace Database\Seeders;

use App\Models\Book;
use App\Models\Category;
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
    }
}
