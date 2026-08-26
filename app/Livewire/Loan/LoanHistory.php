<?php

namespace App\Livewire\Loan;

use App\Models\Loan;
use Livewire\Component;
use Livewire\WithPagination;

class LoanHistory extends Component
{
    use WithPagination;

    public string $status = '';

    public function updatingStatus(): void
    {
        $this->resetPage();
    }

    public function render()
    {
        $loans = Loan::with(['book', 'fine'])
            ->where('user_id', auth()->id())
            ->when($this->status, function ($q) {
                $q->where('status', $this->status);
            })
            ->latest()
            ->paginate(10);

        return view('livewire.loan.loan-history', compact('loans'))
            ->layout('components.layouts.app', ['title' => 'Riwayat Peminjaman']);
    }
}
