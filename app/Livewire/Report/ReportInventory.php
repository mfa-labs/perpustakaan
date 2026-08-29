<?php

namespace App\Livewire\Report;

use App\Models\Book;
use Livewire\Component;
use Livewire\WithPagination;

class ReportInventory extends Component
{
    use WithPagination;

    public string $search = '';
    public string $stockFilter = '';

    public function updatingSearch(): void
    {
        $this->resetPage();
    }

    public function updatingStockFilter(): void
    {
        $this->resetPage();
    }

    public function render()
    {
        $books = Book::with('category')
            ->when($this->search, function ($q) {
                $q->where(function ($sub) {
                    $sub->where('title', 'like', "%{$this->search}%")
                        ->orWhere('author', 'like', "%{$this->search}%")
                        ->orWhere('isbn', 'like', "%{$this->search}%");
                });
            })
            ->when($this->stockFilter === 'available', fn($q) => $q->where('stock', '>', 0))
            ->when($this->stockFilter === 'empty', fn($q) => $q->where('stock', 0))
            ->orderBy('title')
            ->paginate(15);

        $stats = [
            'total' => Book::count(),
            'totalCopies' => Book::sum('stock'),
            'available' => Book::where('stock', '>', 0)->count(),
            'empty' => Book::where('stock', 0)->count(),
        ];

        return view('livewire.report.report-inventory', compact('books', 'stats'))
            ->layout('components.layouts.app', ['title' => 'Laporan Inventaris']);
    }
}
