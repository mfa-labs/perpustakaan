<?php

namespace App\Livewire\PublicPage;

use App\Models\Book;
use Livewire\Component;

class BookDetail extends Component
{
    public Book $book;

    public function mount(string $id): void
    {
        $this->book = Book::with('category')->findOrFail($id);
    }

    public function render()
    {
        return view('livewire.public-page.book-detail')
            ->layout('components.layouts.public', ['title' => $this->book->title . ' — Perpustakaan']);
    }
}
