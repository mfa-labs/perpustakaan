<?php

namespace App\Http\Controllers;

use App\Models\Book;
use App\Models\Category;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Hash;

class ImportController extends Controller
{
    public function downloadBookTemplate()
    {
        $headers = ['title', 'author', 'publisher', 'year', 'isbn', 'stock', 'synopsis', 'category'];
        $sample = ['Laskar Pelangi', 'Andrea Hirata', 'Bentang', '2005', '978-602-290-078-9', '30', 'Novel inspiratif anak-anak Belitong', 'Novel'];

        $callback = function () use ($headers, $sample) {
            $handle = fopen('php://output', 'w');
            fputcsv($handle, $headers);
            fputcsv($handle, $sample);
            fclose($handle);
        };

        return response()->stream($callback, 200, [
            'Content-Type' => 'text/csv',
            'Content-Disposition' => 'attachment; filename="template-import-buku.csv"',
        ]);
    }

    public function downloadStudentTemplate()
    {
        $headers = ['nisn', 'name', 'email', 'password'];
        $sample = ['0081234003', 'Budi Santoso', 'budi@siswa.sch.id', 'password'];

        $callback = function () use ($headers, $sample) {
            $handle = fopen('php://output', 'w');
            fputcsv($handle, $headers);
            fputcsv($handle, $sample);
            fclose($handle);
        };

        return response()->stream($callback, 200, [
            'Content-Type' => 'text/csv',
            'Content-Disposition' => 'attachment; filename="template-import-siswa.csv"',
        ]);
    }

    public function showBookImport()
    {
        $title = 'Import Katalog Buku';
        return view('livewire.book.book-import-form', compact('title'));
    }

    public function showStudentImport()
    {
        $title = 'Import Data Siswa';
        return view('livewire.user.student-import-form', compact('title'));
    }

    public function processBookImport(Request $request)
    {
        $request->validate([
            'csv_file' => 'required|file|mimes:csv,txt|max:10240',
        ]);

        $handle = fopen($request->file('csv_file')->getRealPath(), 'r');
        $headers = fgetcsv($handle);
        $headers = array_map('trim', $headers);

        $rows = [];
        while (($row = fgetcsv($handle)) !== false) {
            if (count($row) === count($headers)) {
                $rows[] = array_combine($headers, $row);
            }
        }
        fclose($handle);

        $categories = Category::pluck('id', 'name')->toArray();
        $errors = [];
        $successCount = 0;

        foreach ($rows as $index => $row) {
            $line = $index + 2;

            $title = $row['title'] ?? $row['judul'] ?? '';
            $author = $row['author'] ?? $row['pengarang'] ?? '';
            $publisher = $row['publisher'] ?? $row['penerbit'] ?? '';
            $year = $row['year'] ?? $row['tahun'] ?? '';
            $isbn = $row['isbn'] ?? '';
            $stock = $row['stock'] ?? $row['stok'] ?? 1;
            $synopsis = $row['synopsis'] ?? $row['sinopsis'] ?? '';
            $categoryName = $row['category'] ?? $row['kategori'] ?? '';

            if (empty($title) || empty($author)) {
                $errors[] = "Baris {$line}: Judul dan Pengarang wajib diisi.";
                continue;
            }

            $categoryId = $categories[$categoryName] ?? null;
            if (!$categoryId && !empty($categoryName)) {
                $cat = Category::firstOrCreate(['name' => $categoryName]);
                $categoryId = $cat->id;
            }

            Book::create([
                'title' => $title,
                'author' => $author,
                'publisher' => $publisher,
                'year' => $year,
                'isbn' => $isbn,
                'stock' => (int) $stock,
                'synopsis' => $synopsis,
                'category_id' => $categoryId,
            ]);

            $successCount++;
        }

        $totalRows = count($rows);
        $route = auth()->user()->isAdmin() ? 'admin.books.index' : 'pustakawan.books.index';

        if ($successCount > 0) {
            return redirect()->route($route)
                ->with('success', "Import selesai. Berhasil: {$successCount} dari {$totalRows} baris.");
        }

        return redirect()->back()->with('error', "Import gagal. " . implode(' ', $errors));
    }

    public function processStudentImport(Request $request)
    {
        $request->validate([
            'csv_file' => 'required|file|mimes:csv,txt|max:10240',
        ]);

        $handle = fopen($request->file('csv_file')->getRealPath(), 'r');
        $headers = fgetcsv($handle);
        $headers = array_map('trim', $headers);

        $rows = [];
        while (($row = fgetcsv($handle)) !== false) {
            if (count($row) === count($headers)) {
                $rows[] = array_combine($headers, $row);
            }
        }
        fclose($handle);

        $errors = [];
        $successCount = 0;

        foreach ($rows as $index => $row) {
            $line = $index + 2;

            $nisn = $row['nisn'] ?? '';
            $name = $row['name'] ?? $row['nama'] ?? '';
            $email = $row['email'] ?? '';
            $password = $row['password'] ?? 'password';

            if (empty($nisn) || empty($name)) {
                $errors[] = "Baris {$line}: NISN dan Nama wajib diisi.";
                continue;
            }

            if (User::where('nisn', $nisn)->exists()) {
                $errors[] = "Baris {$line}: NISN {$nisn} sudah terdaftar.";
                continue;
            }

            if (empty($email)) {
                $email = $nisn . '@siswa.sch.id';
            }

            User::create([
                'nisn' => $nisn,
                'name' => $name,
                'email' => $email,
                'password' => Hash::make($password),
                'role' => 'siswa',
            ]);

            $successCount++;
        }

        $totalRows = count($rows);
        $route = auth()->user()->isAdmin() ? 'admin.users.index' : 'pustakawan.users.index';

        if ($successCount > 0) {
            return redirect()->route($route)
                ->with('success', "Import selesai. Berhasil: {$successCount} dari {$totalRows} baris.");
        }

        return redirect()->back()->with('error', "Import gagal. " . implode(' ', $errors));
    }
}
