<?php

namespace App\Http\Controllers;

use App\Models\Fine;
use App\Models\Loan;
use App\Models\Setting;
use Illuminate\Http\Request;

class LoanReturnController extends Controller
{
    public function store(Request $request)
    {
        $request->validate([
            'loan_id' => 'required|exists:loans,id',
        ]);

        $loan = Loan::with(['user', 'book'])->findOrFail($request->loan_id);

        if ($loan->status !== 'active') {
            return back()->withErrors(['loan_id' => 'Peminjaman ini sudah dikembalikan.']);
        }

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
            $daysOverdue = $loan->due_date->diffInDays($returnDate);
            $msg .= " Denda: Rp " . number_format($fineAmount, 0, ',', '.') . " ({$daysOverdue} hari x Rp " . number_format($finePerDay, 0, ',', '.') . ")";
        }

        $route = auth()->user()->isAdmin() ? 'admin.loans.index' : 'pustakawan.loans.index';
        return redirect()->route($route)->with('success', $msg);
    }
}
