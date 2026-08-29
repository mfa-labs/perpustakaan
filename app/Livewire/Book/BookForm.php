<?php

namespace App\Livewire\Book;

use App\Models\Book;
use App\Models\Category;
use Livewire\Component;

class BookForm extends Component
{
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

    public function render()
    {
        $categories = Category::orderBy('name')->get();

        return view('livewire.book.book-form', compact('categories'))
            ->layout('components.layouts.app', [
                'title' => $this->bookId ? 'Edit Buku' : 'Tambah Buku',
            ]);
    }
}
