<?php

namespace App\Livewire\Dashboard;

use App\Models\Book;
use App\Models\Fine;
use App\Models\Loan;
use App\Models\User;
use App\Models\VisitLog;
use Livewire\Component;

class DashboardAdmin extends Component
{
    public function render()
    {
        $totalBooks = Book::sum('stock');
        $totalUsers = User::count();
        $activeStudents = User::where('role', 'siswa')->count();
        $activeLibrarians = User::where('role', 'pustakawan')->count();
        $activeLoans = Loan::where('status', 'active')->count();
        $unpaidFines = Fine::where('paid', false)->sum('amount');
        $todayLoans = Loan::whereDate('loan_date', today())->count();
        $overdueLoans = Loan::where('status', 'active')->where('due_date', '<', today())->count();
        $todayVisits = VisitLog::whereDate('entry_time', today())->count();

        $weeklyLoans = Loan::where('loan_date', '>=', now()->subWeek())->count();
        $monthlyLoans = Loan::where('loan_date', '>=', now()->subMonth())->count();

        return view('livewire.dashboard.admin', compact(
            'totalBooks',
            'totalUsers',
            'activeStudents',
            'activeLibrarians',
            'activeLoans',
            'unpaidFines',
            'todayLoans',
            'overdueLoans',
            'todayVisits',
            'weeklyLoans',
            'monthlyLoans',
        ))->layout('components.layouts.app', ['title' => 'Dashboard Admin']);
    }
}
