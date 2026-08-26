<?php

use App\Livewire\Auth\Login;
use App\Livewire\Auth\Register;
use App\Livewire\Book\BookForm;
use App\Livewire\Book\BookList;
use App\Livewire\Category\CategoryList;
use App\Livewire\Dashboard\DashboardAdmin;
use App\Livewire\Dashboard\DashboardPustakawan;
use App\Livewire\Loan\LoanHistory;
use App\Livewire\Loan\LoanList;
use App\Livewire\Loan\LoanProcess;
use App\Livewire\Loan\LoanReturn;
use Illuminate\Support\Facades\Route;

// Public routes
Route::get('/', function () {
    return view('welcome');
});

// Auth routes
Route::get('/login', Login::class)->name('login');
Route::get('/register', Register::class)->name('register');

Route::post('/logout', function () {
    auth()->logout();
    session()->invalidate();
    session()->regenerateToken();
    return redirect('/');
})->name('logout');

// Admin routes
Route::prefix('admin')->name('admin.')->middleware(['auth', 'role:admin'])->group(function () {
    Route::get('/dashboard', DashboardAdmin::class)->name('dashboard');
    Route::get('/books', BookList::class)->name('books.index');
    Route::get('/books/create', BookForm::class)->name('books.create');
    Route::get('/books/{id}/edit', BookForm::class)->name('books.edit');
    Route::get('/categories', CategoryList::class)->name('categories.index');
    Route::get('/loans', LoanList::class)->name('loans.index');
    Route::get('/loans/create', LoanProcess::class)->name('loans.create');
    Route::get('/loans/return', LoanReturn::class)->name('loans.return');
    Route::get('/fines', function () { return view('welcome'); })->name('fines.index');
    Route::get('/users', function () { return view('welcome'); })->name('users.index');
    Route::get('/guest-books', function () { return view('welcome'); })->name('guest-books.index');
    Route::get('/visit-logs', function () { return view('welcome'); })->name('visit-logs.index');
});

// Pustakawan routes
Route::prefix('pustakawan')->name('pustakawan.')->middleware(['auth', 'role:pustakawan,admin'])->group(function () {
    Route::get('/dashboard', DashboardPustakawan::class)->name('dashboard');
    Route::get('/books', BookList::class)->name('books.index');
    Route::get('/books/create', BookForm::class)->name('books.create');
    Route::get('/books/{id}/edit', BookForm::class)->name('books.edit');
    Route::get('/categories', CategoryList::class)->name('categories.index');
    Route::get('/loans', LoanList::class)->name('loans.index');
    Route::get('/loans/create', LoanProcess::class)->name('loans.create');
    Route::get('/loans/return', LoanReturn::class)->name('loans.return');
    Route::get('/fines', function () { return view('welcome'); })->name('fines.index');
    Route::get('/guest-books', function () { return view('welcome'); })->name('guest-books.index');
    Route::get('/visit-logs', function () { return view('welcome'); })->name('visit-logs.index');
});

// Siswa routes
Route::prefix('siswa')->name('siswa.')->middleware(['auth', 'role:siswa'])->group(function () {
    Route::get('/dashboard', function () {
        return view('welcome');
    })->name('dashboard');
    Route::get('/loans', LoanHistory::class)->name('loans.index');
});
