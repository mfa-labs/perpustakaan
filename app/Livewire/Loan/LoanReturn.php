<?php

namespace App\Livewire\Loan;

use App\Models\Fine;
use App\Models\Loan;
use App\Models\Setting;
use Livewire\Component;

class LoanReturn extends Component
{
    public string $searchNisn = '';
    public ?Loan $selectedLoan = null;
    public string $loanId = '';
    public bool $showConfirmModal = false;

    public string $error = '';

    public function updatedSearchNisn(): void
    {
        $this->selectedLoan = null;
        $this->error = '';
    }

    public function searchLoan(): void
    {
        $this->error = '';
        $this->selectedLoan = null;

        if (empty($this->loanId)) {
            $this->error = 'Masukkan ID peminjaman.';
            return;
        }

        $loan = Loan::with(['user', 'book'])
            ->where('id', $this->loanId)
            ->where('status', 'active')
            ->first();

        if (!$loan) {
            $this->error = 'Peminjaman aktif tidak ditemukan.';
            return;
        }

        $this->selectedLoan = $loan;
    }

    public function confirmReturn(): void
    {
        $this->showConfirmModal = true;
    }

    public function processReturn()
    {
        if (!$this->selectedLoan) return;

        $loan = Loan::findOrFail($this->selectedLoan->id);
        $today = now()->toDateString();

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
            'return_date' => $today,
            'status' => 'returned',
        ]);

        $msg = 'Pengembalian berhasil.';
        if ($fineAmount > 0) {
            $msg .= " Denda: Rp " . number_format($fineAmount, 0, ',', '.');
        }
        session()->flash('success', $msg);

        $route = auth()->user()->isAdmin() ? 'admin.loans.index' : 'pustakawan.loans.index';
        return redirect()->route($route);
    }

    public function render()
    {
        return view('livewire.loan.loan-return')
            ->layout('components.layouts.app', ['title' => 'Pengembalian Buku']);
    }
}
