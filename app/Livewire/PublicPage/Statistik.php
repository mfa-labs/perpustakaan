<?php

namespace App\Livewire\PublicPage;

use App\Models\Book;
use App\Models\Loan;
use App\Models\PageVisit;
use App\Models\User;
use App\Models\VisitLog;
use Carbon\Carbon;
use Livewire\Component;

class Statistik extends Component
{
    public function render()
    {
        $today = Carbon::today();

        // Kunjungan web (7 hari terakhir)
        $webVisits7Days = PageVisit::where('created_at', '>=', $today->copy()->subDays(6)->startOfDay())
            ->selectRaw('DATE(created_at) as date, COUNT(*) as total')
            ->groupBy('date')
            ->orderBy('date')
            ->get();

        // Kunjungan perpustakaan (7 hari terakhir)
        $libraryVisits7Days = VisitLog::where('entry_time', '>=', $today->copy()->subDays(6)->startOfDay())
            ->selectRaw('DATE(entry_time) as date, COUNT(*) as total')
            ->groupBy('date')
            ->orderBy('date')
            ->get();

        // Peminjaman (7 hari terakhir)
        $loans7Days = Loan::where('loan_date', '>=', $today->copy()->subDays(6)->startOfDay())
            ->selectRaw('DATE(loan_date) as date, COUNT(*) as total')
            ->groupBy('date')
            ->orderBy('date')
            ->get();

        // Total summary
        $totalWebVisits = PageVisit::count();
        $totalLibraryVisits = VisitLog::count();
        $totalBooks = Book::sum('stock');
        $totalMembers = User::where('role', 'siswa')->count();
        $totalLoans = Loan::count();
        $activeLoans = Loan::where('status', 'active')->count();
        $todayWebVisits = PageVisit::whereDate('created_at', $today)->count();
        $todayLibraryVisits = VisitLog::whereDate('entry_time', $today)->count();

        // Kategori populer (top 5)
        $popularCategories = Book::select('category_id', \DB::raw('SUM(stock) as total'))
            ->groupBy('category_id')
            ->with('category:id,name')
            ->orderByDesc('total')
            ->limit(5)
            ->get();

        // Buku terbaru
        $latestBooks = Book::with('category:id,name')->latest()->limit(5)->get();

        return view('livewire.public-page.statistik', compact(
            'webVisits7Days',
            'libraryVisits7Days',
            'loans7Days',
            'totalWebVisits',
            'totalLibraryVisits',
            'totalBooks',
            'totalMembers',
            'totalLoans',
            'activeLoans',
            'todayWebVisits',
            'todayLibraryVisits',
            'popularCategories',
            'latestBooks',
        ))->layout('components.layouts.public', ['title' => 'Statistik']);
    }
}
