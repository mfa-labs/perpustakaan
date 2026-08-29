<?php

namespace App\Livewire\Loan;

use App\Models\Loan;
use Livewire\Component;

class LoanReturn extends Component
{
    public string $search = '';
    public ?int $selectedLoanId = null;

    public function updatedSearch(): void
    {
        $this->selectedLoanId = null;
    }

    public function render()
    {
        $this->selectedLoanId = request('loan_id') ? (int) request('loan_id') : $this->selectedLoanId;

        $activeLoans = Loan::with(['user', 'book'])
            ->where('status', 'active')
            ->when($this->search, function ($q) {
                $q->where(function ($sub) {
                    $sub->whereHas('user', fn($u) => $u->where('name', 'like', "%{$this->search}%")
                        ->orWhere('nisn', 'like', "%{$this->search}%"))
                        ->orWhereHas('book', fn($b) => $b->where('title', 'like', "%{$this->search}%"));
                });
            })
            ->latest()
            ->get();

        $selectedLoan = $this->selectedLoanId
            ? Loan::with(['user', 'book'])->find($this->selectedLoanId)
            : null;

        return view('livewire.loan.loan-return', compact('activeLoans', 'selectedLoan'))
            ->layout('components.layouts.app', ['title' => 'Pengembalian Buku']);
    }
}
