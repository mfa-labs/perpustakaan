<?php

use App\Http\Controllers\BookController;
use App\Http\Controllers\CategoryController;
use App\Http\Controllers\ImportController;
use App\Http\Controllers\LoanController;
use App\Http\Controllers\LoanReturnController;
use App\Http\Controllers\ProfileController;
use App\Http\Controllers\ReportLoanHistoryController;
use App\Livewire\Auth\Login;
use App\Livewire\Auth\Register;
use App\Livewire\Book\BookForm;
use App\Livewire\Book\BookList;
use App\Livewire\Category\CategoryList;
use App\Livewire\Dashboard\DashboardAdmin;
use App\Livewire\Dashboard\DashboardPustakawan;
use App\Livewire\Fine\FineList;
use App\Livewire\Fine\FineProcess;
use App\Livewire\GuestBook\GuestBookForm;
use App\Livewire\GuestBook\GuestBookList;
use App\Livewire\Loan\LoanHistory;
use App\Livewire\Loan\LoanList;
use App\Livewire\Loan\LoanProcess;
use App\Livewire\Loan\LoanReturn;
use App\Livewire\LiteraryWork\LiteraryWorkForm;
use App\Livewire\LiteraryWork\LiteraryWorkList;
use App\Livewire\Announcement\AnnouncementList;
use App\Livewire\Announcement\AnnouncementForm;
use App\Livewire\Settings\SettingsPage;
use App\Livewire\PublicPage\BookDetail;
use App\Livewire\PublicPage\Katalog;
use App\Livewire\PublicPage\LiteraryWorkDetail;
use App\Livewire\PublicPage\PojokLiterasi;
use App\Livewire\PublicPage\Statistik;
use App\Livewire\PublicPage\SubmitForm;
use App\Livewire\PublicPage\Sop;
use App\Livewire\PublicPage\Profil;
use App\Livewire\PublicPage\Faq;
use App\Livewire\PublicPage\Pengumuman;
use App\Livewire\PublicPage\AnnouncementDetail;
use App\Livewire\Report\ReportFine;
use App\Livewire\Report\ReportInventory;
use App\Livewire\Report\ReportLoan;
use App\Livewire\Report\ReportReturn;
use App\Livewire\Report\ReportVisit;
use App\Livewire\User\UserList;
use App\Livewire\VisitLog\VisitLogForm;
use App\Livewire\VisitLog\VisitLogList;
use Illuminate\Support\Facades\Route;

// Public routes
Route::get('/', function () {
    return view('welcome');
});
Route::get('/katalog', Katalog::class)->name('public.katalog');
Route::get('/katalog/{id}', BookDetail::class)->name('public.book');
Route::get('/hubungi-kami', GuestBookForm::class)->name('public.contact');
Route::get('/log-kunjungan', VisitLogForm::class)->name('public.visit-log');
Route::get('/statistik', Statistik::class)->name('public.statistik');
Route::get('/pojok-literasi', PojokLiterasi::class)->name('public.literary-works');
Route::get('/pojok-literasi/kirim', SubmitForm::class)->name('public.literary-work.submit');
Route::get('/pojok-literasi/{id}', LiteraryWorkDetail::class)->name('public.literary-work');
Route::get('/sop', Sop::class)->name('public.sop');
Route::get('/profil', Profil::class)->name('public.profil');
Route::get('/faq', Faq::class)->name('public.faq');
Route::get('/pengumuman', Pengumuman::class)->name('public.announcements');
Route::get('/pengumuman/{id}', AnnouncementDetail::class)->name('public.announcement');

// Auth routes
Route::get('/login', Login::class)->name('login');
Route::get('/register', Register::class)->name('register');

Route::post('/logout', function () {
    auth()->logout();
    session()->invalidate();
    session()->regenerateToken();
    return redirect('/');
})->name('logout');

Route::middleware('auth')->group(function () {
    Route::get('/ganti-password', [ProfileController::class, 'showChangePassword'])->name('profile.change-password');
    Route::put('/ganti-password', [ProfileController::class, 'updatePassword'])->name('profile.update-password');
});

Route::post('/loans', [LoanController::class, 'store'])->name('loans.store');
Route::post('/loans/return', [LoanReturnController::class, 'store'])->name('loans.return.store');

// Admin routes
Route::prefix('admin')->name('admin.')->middleware(['auth', 'role:admin'])->group(function () {
    Route::get('/dashboard', DashboardAdmin::class)->name('dashboard');
    Route::get('/books', BookList::class)->name('books.index');
    Route::get('/books/create', BookForm::class)->name('books.create');
    Route::get('/books/{id}/edit', BookForm::class)->name('books.edit');
    Route::post('/books', [BookController::class, 'store'])->name('books.store');
    Route::put('/books/{id}', [BookController::class, 'update'])->name('books.update');
    Route::get('/categories', CategoryList::class)->name('categories.index');
    Route::post('/categories', [CategoryController::class, 'store'])->name('categories.store');
    Route::put('/categories/{id}', [CategoryController::class, 'update'])->name('categories.update');
    Route::delete('/categories/{id}', [CategoryController::class, 'destroy'])->name('categories.destroy');
    Route::get('/loans', LoanList::class)->name('loans.index');
    Route::get('/loans/create', LoanProcess::class)->name('loans.create');
    Route::get('/loans/return', LoanReturn::class)->name('loans.return');
    Route::get('/fines', FineList::class)->name('fines.index');
    Route::get('/fines/pay', FineProcess::class)->name('fines.pay');
    Route::get('/guest-books', GuestBookList::class)->name('guest-books.index');
    Route::get('/visit-logs', VisitLogList::class)->name('visit-logs.index');
    Route::get('/users', UserList::class)->name('users.index');
    Route::get('/users/import', [ImportController::class, 'showStudentImport'])->name('users.import');
    Route::post('/users/import', [ImportController::class, 'processStudentImport'])->name('users.import.process');
    Route::get('/users/import-template', [ImportController::class, 'downloadStudentTemplate'])->name('users.import-template');
    Route::get('/books/import', [ImportController::class, 'showBookImport'])->name('books.import');
    Route::post('/books/import', [ImportController::class, 'processBookImport'])->name('books.import.process');
    Route::get('/books/import-template', [ImportController::class, 'downloadBookTemplate'])->name('books.import-template');
    Route::get('/reports/loans', ReportLoan::class)->name('reports.loans');
    Route::get('/reports/returns', ReportReturn::class)->name('reports.returns');
    Route::get('/reports/fines', ReportFine::class)->name('reports.fines');
    Route::get('/reports/inventory', ReportInventory::class)->name('reports.inventory');
    Route::get('/reports/visit', ReportVisit::class)->name('reports.visit');
    Route::get('/reports/visit/export', function () {
        $from = request('date_from', now()->subDays(6)->format('Y-m-d'));
        $to = request('date_to', now()->format('Y-m-d'));

        $logs = \App\Models\VisitLog::whereBetween('entry_time', [
            \Carbon\Carbon::parse($from)->startOfDay(),
            \Carbon\Carbon::parse($to)->endOfDay(),
        ])->get();

        $grouped = $logs->groupBy(fn($log) => \Carbon\Carbon::parse($log->entry_time)->format('Y-m-d'));

        $callback = function () use ($grouped, $from, $to) {
            $handle = fopen('php://output', 'w');
            fputcsv($handle, ['Tanggal', 'Check-In', 'Check-Out', 'Rata-rata Durasi (menit)']);

            $current = \Carbon\Carbon::parse($from)->startOfDay();
            $toCarbon = \Carbon\Carbon::parse($to)->endOfDay();

            while ($current->lte($toCarbon)) {
                $dateKey = $current->format('Y-m-d');
                $dayLogs = $grouped->get($dateKey, collect());
                $checkIn = $dayLogs->count();
                $checkOut = $dayLogs->whereNotNull('exit_time')->count();
                $durations = $dayLogs->filter(fn($l) => $l->exit_time)
                    ->map(fn($l) => \Carbon\Carbon::parse($l->entry_time)->diffInMinutes(\Carbon\Carbon::parse($l->exit_time)));
                $avgDuration = $durations->count() > 0 ? round($durations->avg()) : 0;

                fputcsv($handle, [
                    $current->format('d M Y'),
                    $checkIn,
                    $checkOut,
                    $avgDuration,
                ]);
                $current->addDay();
            }
            fclose($handle);
        };

        $filename = "laporan-kunjungan-{$from}-sd-{$to}.csv";
        return response()->stream($callback, 200, [
            'Content-Type' => 'text/csv',
            'Content-Disposition' => "attachment; filename=\"{$filename}\"",
        ]);
    })->name('reports.visit.export');
    Route::get('/reports/loan-history', [ReportLoanHistoryController::class, 'index'])->name('reports.loan-history');
    Route::get('/reports/loan-history/export', [ReportLoanHistoryController::class, 'export'])->name('reports.loan-history.export');
    Route::get('/literary-works', LiteraryWorkList::class)->name('literary-works.index');
    Route::get('/literary-works/create', LiteraryWorkForm::class)->name('literary-works.create');
    Route::get('/literary-works/{id}/edit', LiteraryWorkForm::class)->name('literary-works.edit');
    Route::get('/announcements', AnnouncementList::class)->name('announcements.index');
    Route::get('/announcements/create', AnnouncementForm::class)->name('announcements.create');
    Route::get('/announcements/{id}/edit', AnnouncementForm::class)->name('announcements.edit');
    Route::get('/settings', SettingsPage::class)->name('settings');
});

// Pustakawan routes
Route::prefix('pustakawan')->name('pustakawan.')->middleware(['auth', 'role:pustakawan,admin'])->group(function () {
    Route::get('/dashboard', DashboardPustakawan::class)->name('dashboard');
    Route::get('/books', BookList::class)->name('books.index');
    Route::get('/books/create', BookForm::class)->name('books.create');
    Route::get('/books/{id}/edit', BookForm::class)->name('books.edit');
    Route::post('/books', [BookController::class, 'store'])->name('books.store');
    Route::put('/books/{id}', [BookController::class, 'update'])->name('books.update');
    Route::get('/categories', CategoryList::class)->name('categories.index');
    Route::post('/categories', [CategoryController::class, 'store'])->name('categories.store');
    Route::put('/categories/{id}', [CategoryController::class, 'update'])->name('categories.update');
    Route::delete('/categories/{id}', [CategoryController::class, 'destroy'])->name('categories.destroy');
    Route::get('/loans', LoanList::class)->name('loans.index');
    Route::get('/loans/create', LoanProcess::class)->name('loans.create');
    Route::get('/loans/return', LoanReturn::class)->name('loans.return');
    Route::get('/fines', FineList::class)->name('fines.index');
    Route::get('/fines/pay', FineProcess::class)->name('fines.pay');
    Route::get('/guest-books', GuestBookList::class)->name('guest-books.index');
    Route::get('/visit-logs', VisitLogList::class)->name('visit-logs.index');
    Route::get('/reports/loans', ReportLoan::class)->name('reports.loans');
    Route::get('/reports/returns', ReportReturn::class)->name('reports.returns');
    Route::get('/reports/fines', ReportFine::class)->name('reports.fines');
    Route::get('/reports/inventory', ReportInventory::class)->name('reports.inventory');
    Route::get('/reports/visit', ReportVisit::class)->name('reports.visit');
    Route::get('/reports/visit/export', function () {
        $from = request('date_from', now()->subDays(6)->format('Y-m-d'));
        $to = request('date_to', now()->format('Y-m-d'));

        $logs = \App\Models\VisitLog::whereBetween('entry_time', [
            \Carbon\Carbon::parse($from)->startOfDay(),
            \Carbon\Carbon::parse($to)->endOfDay(),
        ])->get();

        $grouped = $logs->groupBy(fn($log) => \Carbon\Carbon::parse($log->entry_time)->format('Y-m-d'));

        $callback = function () use ($grouped, $from, $to) {
            $handle = fopen('php://output', 'w');
            fputcsv($handle, ['Tanggal', 'Check-In', 'Check-Out', 'Rata-rata Durasi (menit)']);

            $current = \Carbon\Carbon::parse($from)->startOfDay();
            $toCarbon = \Carbon\Carbon::parse($to)->endOfDay();

            while ($current->lte($toCarbon)) {
                $dateKey = $current->format('Y-m-d');
                $dayLogs = $grouped->get($dateKey, collect());
                $checkIn = $dayLogs->count();
                $checkOut = $dayLogs->whereNotNull('exit_time')->count();
                $durations = $dayLogs->filter(fn($l) => $l->exit_time)
                    ->map(fn($l) => \Carbon\Carbon::parse($l->entry_time)->diffInMinutes(\Carbon\Carbon::parse($l->exit_time)));
                $avgDuration = $durations->count() > 0 ? round($durations->avg()) : 0;

                fputcsv($handle, [
                    $current->format('d M Y'),
                    $checkIn,
                    $checkOut,
                    $avgDuration,
                ]);
                $current->addDay();
            }
            fclose($handle);
        };

        $filename = "laporan-kunjungan-{$from}-sd-{$to}.csv";
        return response()->stream($callback, 200, [
            'Content-Type' => 'text/csv',
            'Content-Disposition' => "attachment; filename=\"{$filename}\"",
        ]);
    })->name('reports.visit.export');
    Route::get('/reports/loan-history', [ReportLoanHistoryController::class, 'index'])->name('reports.loan-history');
    Route::get('/reports/loan-history/export', [ReportLoanHistoryController::class, 'export'])->name('reports.loan-history.export');
    Route::get('/users', UserList::class)->name('users.index');
    Route::get('/users/import', [ImportController::class, 'showStudentImport'])->name('users.import');
    Route::post('/users/import', [ImportController::class, 'processStudentImport'])->name('users.import.process');
    Route::get('/users/import-template', [ImportController::class, 'downloadStudentTemplate'])->name('users.import-template');
    Route::get('/books/import', [ImportController::class, 'showBookImport'])->name('books.import');
    Route::post('/books/import', [ImportController::class, 'processBookImport'])->name('books.import.process');
    Route::get('/books/import-template', [ImportController::class, 'downloadBookTemplate'])->name('books.import-template');
});

// Siswa routes
Route::prefix('siswa')->name('siswa.')->middleware(['auth', 'role:siswa'])->group(function () {
    Route::get('/dashboard', \App\Livewire\Dashboard\SiswaDashboard::class)->name('dashboard');
    Route::get('/loans', LoanHistory::class)->name('loans.index');
});
