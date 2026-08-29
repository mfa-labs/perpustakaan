<?php

namespace App\Livewire\Report;

use App\Models\Loan;
use Livewire\Component;
use Livewire\WithPagination;

class ReportReturn extends Component
{
    use WithPagination;

    public string $search = '';
    public string $dateFrom = '';
    public string $dateTo = '';

    public function updatingSearch(): void
    {
        $this->resetPage();
    }

    public function updatedDateFrom(): void
    {
        $this->resetPage();
    }

    public function updatedDateTo(): void
    {
        $this->resetPage();
    }

    public function render()
    {
        $loans = Loan::with(['user', 'book.category'])
            ->where('status', 'returned')
            ->when($this->search, function ($q) {
                $q->where(function ($sub) {
                    $sub->whereHas('user', fn($u) => $u->where('name', 'like', "%{$this->search}%"))
                        ->orWhereHas('book', fn($b) => $b->where('title', 'like', "%{$this->search}%"));
                });
            })
            ->when($this->dateFrom, fn($q) => $q->where('return_date', '>=', $this->dateFrom))
            ->when($this->dateTo, fn($q) => $q->where('return_date', '<=', $this->dateTo))
            ->latest('return_date')
            ->paginate(15);

        $stats = [
            'total' => Loan::where('status', 'returned')->count(),
            'thisMonth' => Loan::where('status', 'returned')->whereMonth('return_date', now()->month)->count(),
        ];

        return view('livewire.report.report-return', compact('loans', 'stats'))
            ->layout('components.layouts.app', ['title' => 'Laporan Pengembalian']);
    }
}
