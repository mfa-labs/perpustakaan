<?php

namespace App\Livewire\Book;

use App\Models\Book;
use App\Models\Category;
use Livewire\Component;
use Livewire\WithFileUploads;

class BookForm extends Component
{
    use WithFileUploads;

    public ?string $bookId = null;
    public string $title = '';
    public string $author = '';
    public string $publisher = '';
    public string $year = '';
    public string $isbn = '';
    public string $edition = '';
    public string $language = 'Indonesia';
    public string $page_count = '';
    public ?string $synopsis = '';
    public int $stock = 1;
    public ?int $categoryId = null;
    public $coverImage = null;
    public ?string $existingCover = null;

    protected array $rules = [
        'title' => 'required|string|max:255',
        'author' => 'required|string|max:255',
        'publisher' => 'required|string|max:255',
        'year' => 'required|digits:4|integer|min:1900|max:2030',
        'isbn' => 'required|string|max:255',
        'edition' => 'nullable|string|max:255',
        'language' => 'required|string|max:255',
        'page_count' => 'nullable|integer|min:1',
        'synopsis' => 'nullable|string',
        'stock' => 'required|integer|min:0',
        'categoryId' => 'required|exists:categories,id',
        'coverImage' => 'nullable|image|max:2048',
    ];

    protected array $messages = [
        'title.required' => 'Judul wajib diisi.',
        'author.required' => 'Pengarang wajib diisi.',
        'publisher.required' => 'Penerbit wajib diisi.',
        'year.required' => 'Tahun terbit wajib diisi.',
        'isbn.required' => 'ISBN wajib diisi.',
        'stock.required' => 'Stok wajib diisi.',
        'categoryId.required' => 'Kategori wajib dipilih.',
    ];

    public function mount(?string $id = null): void
    {
        if ($id) {
            $book = Book::findOrFail($id);
            $this->bookId = $book->id;
            $this->title = $book->title;
            $this->author = $book->author;
            $this->publisher = $book->publisher;
            $this->year = (string) $book->year;
            $this->isbn = $book->isbn;
            $this->edition = $book->edition ?? '';
            $this->language = $book->language;
            $this->page_count = $book->page_count ? (string) $book->page_count : '';
            $this->synopsis = $book->synopsis;
            $this->stock = $book->stock;
            $this->categoryId = $book->category_id;
            $this->existingCover = $book->cover_image;
        }
    }

    public function save()
    {
        $this->validate();

        $data = [
            'title' => $this->title,
            'author' => $this->author,
            'publisher' => $this->publisher,
            'year' => (int) $this->year,
            'isbn' => $this->isbn,
            'edition' => $this->edition ?: null,
            'language' => $this->language,
            'page_count' => $this->page_count ? (int) $this->page_count : null,
            'synopsis' => $this->synopsis,
            'stock' => $this->stock,
            'category_id' => $this->categoryId,
        ];

        if ($this->coverImage) {
            $data['cover_image'] = $this->coverImage->store('covers', 'public');
        }

        if ($this->bookId) {
            Book::findOrFail($this->bookId)->update($data);
            session()->flash('success', 'Buku berhasil diperbarui.');
        } else {
            Book::create($data);
            session()->flash('success', 'Buku berhasil ditambahkan.');
        }

        $route = auth()->user()->isAdmin() ? 'admin.books.index' : 'pustakawan.books.index';
        return redirect()->route($route);
    }

    public function render()
    {
        $categories = Category::orderBy('name')->get();

        return view('livewire.book.book-form', compact('categories'))
            ->layout('components.layouts.app', [
                'title' => $this->bookId ? 'Edit Buku' : 'Tambah Buku',
            ]);
    }
}
