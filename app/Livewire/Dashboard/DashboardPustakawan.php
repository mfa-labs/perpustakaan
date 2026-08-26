<?php

namespace App\Livewire\Dashboard;

use App\Models\Book;
use App\Models\Fine;
use App\Models\Loan;
use App\Models\User;
use App\Models\VisitLog;
use Livewire\Component;

class DashboardPustakawan extends Component
{
    public function render()
    {
        $totalBooks = Book::sum('stock');
        $activeStudents = User::where('role', 'siswa')->count();
        $activeLoans = Loan::where('status', 'active')->count();
        $unpaidFines = Fine::where('paid', false)->sum('amount');
        $todayLoans = Loan::whereDate('loan_date', today())->count();
        $overdueLoans = Loan::where('status', 'active')->where('due_date', '<', today())->count();
        $todayVisits = VisitLog::whereDate('entry_time', today())->count();

        return view('livewire.dashboard.pustakawan', compact(
            'totalBooks',
            'activeStudents',
            'activeLoans',
            'unpaidFines',
            'todayLoans',
            'overdueLoans',
            'todayVisits',
        ))->layout('components.layouts.app', ['title' => 'Dashboard Pustakawan']);
    }
}
