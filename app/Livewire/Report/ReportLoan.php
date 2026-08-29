<?php

namespace App\Livewire\Report;

use App\Models\Loan;
use Livewire\Component;
use Livewire\WithPagination;

class ReportLoan extends Component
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
            ->where('status', 'active')
            ->when($this->search, function ($q) {
                $q->where(function ($sub) {
                    $sub->whereHas('user', fn($u) => $u->where('name', 'like', "%{$this->search}%"))
                        ->orWhereHas('book', fn($b) => $b->where('title', 'like', "%{$this->search}%"));
                });
            })
            ->when($this->dateFrom, fn($q) => $q->where('loan_date', '>=', $this->dateFrom))
            ->when($this->dateTo, fn($q) => $q->where('loan_date', '<=', $this->dateTo))
            ->latest()
            ->paginate(15);

        $stats = [
            'total' => Loan::where('status', 'active')->count(),
            'overdue' => Loan::where('status', 'active')->where('due_date', '<', now())->count(),
        ];

        return view('livewire.report.report-loan', compact('loans', 'stats'))
            ->layout('components.layouts.app', ['title' => 'Laporan Peminjaman Aktif']);
    }
}
