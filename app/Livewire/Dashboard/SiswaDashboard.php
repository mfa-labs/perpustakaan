<?php

namespace App\Livewire\Dashboard;

use App\Models\Loan;
use App\Models\Fine;
use Livewire\Component;

class SiswaDashboard extends Component
{
    public function render()
    {
        $user = auth()->user();

        $activeLoans = Loan::where('user_id', $user->id)
            ->where('status', 'active')
            ->with('book')
            ->get();

        $borrowedCount = $activeLoans->count();
        $maxBorrow = (int) \App\Models\Setting::getValue('max_borrow', 3);

        $dueSoonLoans = $activeLoans->filter(function ($loan) {
            return \Carbon\Carbon::parse($loan->due_date)->diffInDays(now()) <= 3
                && \Carbon\Carbon::parse($loan->due_date)->isFuture();
        });

        $overdueLoans = $activeLoans->filter(function ($loan) {
            return \Carbon\Carbon::parse($loan->due_date)->isPast();
        });

        $totalFines = Fine::where('user_id', $user->id)
            ->where('paid', false)
            ->sum('amount');

        $loanHistory = Loan::where('user_id', $user->id)
            ->with('book')
            ->orderByDesc('loan_date')
            ->limit(5)
            ->get();

        $totalLoans = Loan::where('user_id', $user->id)->count();

        return view('livewire.dashboard.siswa-dashboard', compact(
            'activeLoans', 'borrowedCount', 'maxBorrow',
            'dueSoonLoans', 'overdueLoans', 'totalFines',
            'loanHistory', 'totalLoans'
        ))->layout('components.layouts.app', ['title' => 'Dashboard Siswa']);
    }
}
