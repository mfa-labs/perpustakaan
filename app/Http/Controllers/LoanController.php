<?php

namespace App\Http\Controllers;

use App\Models\Book;
use App\Models\Loan;
use App\Models\Setting;
use App\Models\User;
use Illuminate\Http\Request;

class LoanController extends Controller
{
    public function store(Request $request)
    {
        $request->validate([
            'siswaId' => 'required|exists:users,id',
            'bookId' => 'required|exists:books,id',
        ]);

        $siswa = User::find($request->siswaId);
        $book = Book::find($request->bookId);

        $maxBorrow = (int) Setting::getValue('max_borrow', 3);
        $borrowedCount = $siswa->loans()->where('status', 'active')->count();

        if ($borrowedCount >= $maxBorrow) {
            return back()->withErrors(['siswaId' => "Siswa sudah meminjam {$maxBorrow} buku (maksimal)."]);
        }

        if ($book->available_stock <= 0) {
            return back()->withErrors(['bookId' => 'Stok buku tidak tersedia.']);
        }

        $loanDays = (int) Setting::getValue('loan_days', 7);

        Loan::create([
            'user_id' => $siswa->id,
            'book_id' => $book->id,
            'loan_date' => now()->toDateString(),
            'due_date' => now()->addDays($loanDays)->toDateString(),
            'status' => 'active',
        ]);

        $route = auth()->user()->isAdmin() ? 'admin.loans.index' : 'pustakawan.loans.index';
        return redirect()->route($route)->with('success', "Peminjaman berhasil. Buku harus dikembalikan sebelum " . now()->addDays($loanDays)->format('d M Y') . ".");
    }
}
