<?php

namespace App\Livewire\Loan;

use App\Models\Fine;
use App\Models\Loan;
use App\Models\Setting;
use Livewire\Component;

class LoanReturn extends Component
{
    public string $search = '';
    public ?int $selectedLoanId = null;
    public ?Loan $selectedLoan = null;
    public bool $showConfirmModal = false;
    public string $error = '';

    public function updatedSearch(): void
    {
        $this->selectedLoan = null;
        $this->selectedLoanId = null;
    }

    public function selectLoan(int $id): void
    {
        $this->selectedLoanId = $id;
        $this->selectedLoan = Loan::with(['user', 'book'])->find($id);
        $this->error = '';
    }

    public function confirmReturn(): void
    {
        if (!$this->selectedLoan) {
            $this->error = 'Pilih peminjaman terlebih dahulu.';
            return;
        }
        $this->showConfirmModal = true;
    }

    public function processReturn()
    {
        if (!$this->selectedLoan) return;

        $loan = Loan::findOrFail($this->selectedLoan->id);
        $returnDate = now();
        $finePerDay = (int) Setting::getValue('fine_per_day', 500);
        $fineAmount = 0;

        if ($returnDate->gt($loan->due_date)) {
            $daysOverdue = $loan->due_date->diffInDays($returnDate);
            $fineAmount = $daysOverdue * $finePerDay;

            Fine::create([
                'loan_id' => $loan->id,
                'user_id' => $loan->user_id,
                'amount' => $fineAmount,
                'paid' => false,
            ]);
        }

        $loan->update([
            'return_date' => $returnDate->toDateString(),
            'status' => 'returned',
        ]);

        $msg = 'Pengembalian berhasil.';
        if ($fineAmount > 0) {
            $msg .= " Denda: Rp " . number_format($fineAmount, 0, ',', '.') . " ({$daysOverdue} hari x Rp " . number_format($finePerDay, 0, ',', '.') . ")";
        }
        session()->flash('success', $msg);

        $route = auth()->user()->isAdmin() ? 'admin.loans.index' : 'pustakawan.loans.index';
        return redirect()->route($route);
    }

    public function render()
    {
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

        return view('livewire.loan.loan-return', compact('activeLoans'))
            ->layout('components.layouts.app', ['title' => 'Pengembalian Buku']);
    }
}
