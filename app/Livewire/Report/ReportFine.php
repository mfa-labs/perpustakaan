<?php

namespace App\Livewire\Report;

use App\Models\Fine;
use Livewire\Component;
use Livewire\WithPagination;

class ReportFine extends Component
{
    use WithPagination;

    public string $search = '';
    public string $paidFilter = '';

    public function updatingSearch(): void
    {
        $this->resetPage();
    }

    public function updatingPaidFilter(): void
    {
        $this->resetPage();
    }

    public function render()
    {
        $fines = Fine::with(['user', 'loan.book'])
            ->when($this->search, function ($q) {
                $q->where(function ($sub) {
                    $sub->whereHas('user', fn($u) => $u->where('name', 'like', "%{$this->search}%"))
                        ->orWhereHas('loan.book', fn($b) => $b->where('title', 'like', "%{$this->search}%"));
                });
            })
            ->when($this->paidFilter !== '', function ($q) {
                $q->where('paid', $this->paidFilter === 'paid');
            })
            ->latest()
            ->paginate(15);

        $stats = [
            'totalUnpaid' => Fine::where('paid', false)->sum('amount'),
            'totalPaid' => Fine::where('paid', true)->sum('amount'),
            'countUnpaid' => Fine::where('paid', false)->count(),
        ];

        return view('livewire.report.report-fine', compact('fines', 'stats'))
            ->layout('components.layouts.app', ['title' => 'Laporan Denda']);
    }
}
