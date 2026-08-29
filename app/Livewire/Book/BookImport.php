<?php

namespace App\Livewire\Book;

use App\Models\Book;
use App\Models\Category;
use Livewire\Component;
use Livewire\WithFileUploads;

class BookImport extends Component
{
    use WithFileUploads;

    public $csvFile;
    public array $preview = [];
    public array $errors = [];
    public int $totalRows = 0;
    public int $successCount = 0;
    public bool $imported = false;
    public bool $done = false;

    public function updatedCsvFile(): void
    {
        $this->preview = [];
        $this->errors = [];
        $this->done = false;
        $this->imported = false;

        if ($this->csvFile) {
            $rows = $this->parseCsv();
            $this->totalRows = count($rows);
            $this->preview = array_slice($rows, 0, 10);
        }
    }

    private function parseCsv(): array
    {
        $path = $this->csvFile->getRealPath();
        $handle = fopen($path, 'r');
        $headers = fgetcsv($handle);
        $headers = array_map('trim', $headers);

        $rows = [];
        while (($row = fgetcsv($handle)) !== false) {
            if (count($row) === count($headers)) {
                $rows[] = array_combine($headers, $row);
            }
        }
        fclose($handle);
        return $rows;
    }

    public function import(): void
    {
        if (!$this->csvFile) {
            $this->errors[] = 'Pilih file CSV terlebih dahulu.';
            return;
        }

        $rows = $this->parseCsv();
        $this->totalRows = count($rows);
        $this->errors = [];
        $this->successCount = 0;

        $categories = Category::pluck('id', 'name')->toArray();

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
                $this->errors[] = "Baris {$line}: Judul dan Pengarang wajib diisi.";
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

            $this->successCount++;
        }

        $this->done = true;
        $this->imported = $this->successCount > 0;
    }

    public function resetImport(): void
    {
        $this->csvFile = null;
        $this->preview = [];
        $this->errors = [];
        $this->totalRows = 0;
        $this->successCount = 0;
        $this->imported = false;
        $this->done = false;
    }

    public function render()
    {
        return view('livewire.book.book-import')
            ->layout('components.layouts.app', ['title' => 'Import Katalog Buku']);
    }
}
