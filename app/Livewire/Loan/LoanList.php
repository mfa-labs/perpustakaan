<?php

namespace App\Livewire\Loan;

use App\Models\Loan;
use Livewire\Component;
use Livewire\WithPagination;

class LoanList extends Component
{
    use WithPagination;

    public string $search = '';
    public string $status = '';
    public bool $showExtendModal = false;
    public string $extendLoanId = '';

    public function updatingSearch(): void
    {
        $this->resetPage();
    }

    public function updatingStatus(): void
    {
        $this->resetPage();
    }

    public function confirmExtend(string $loanId): void
    {
        $this->extendLoanId = $loanId;
        $this->showExtendModal = true;
    }

    public function extend(): void
    {
        $loan = Loan::findOrFail($this->extendLoanId);

        $maxExtension = (int) \App\Models\Setting::getValue('max_extension', 1);
        $loanDays = (int) \App\Models\Setting::getValue('loan_days', 7);

        if ($loan->extension_count >= $maxExtension) {
            session()->flash('error', 'Buku sudah tidak bisa diperpanjang.');
            $this->showExtendModal = false;
            return;
        }

        $hasQueue = Loan::where('book_id', $loan->book_id)
            ->where('status', 'active')
            ->where('id', '!=', $loan->id)
            ->exists();

        if ($hasQueue) {
            session()->flash('error', 'Tidak bisa diperpanjang karena ada peminjam lain yang menunggu.');
            $this->showExtendModal = false;
            return;
        }

        $loan->update([
            'due_date' => $loan->due_date->addDays($loanDays),
            'extension_count' => $loan->extension_count + 1,
        ]);

        $this->showExtendModal = false;
        session()->flash('success', 'Peminjaman berhasil diperpanjang.');
    }

    public function render()
    {
        $loans = Loan::with(['user', 'book'])
            ->when($this->search, function ($q) {
                $q->where(function ($sub) {
                    $sub->whereHas('user', fn($u) => $u->where('name', 'like', "%{$this->search}%"))
                        ->orWhereHas('book', fn($b) => $b->where('title', 'like', "%{$this->search}%"));
                });
            })
            ->when($this->status, function ($q) {
                $q->where('status', $this->status);
            })
            ->latest()
            ->paginate(15);

        return view('livewire.loan.loan-list', compact('loans'))
            ->layout('components.layouts.app', ['title' => 'Peminjaman']);
    }
}
