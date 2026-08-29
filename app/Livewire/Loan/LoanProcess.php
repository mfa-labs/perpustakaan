<?php

namespace App\Livewire\Loan;

use App\Models\Book;
use App\Models\User;
use Livewire\Component;

class LoanProcess extends Component
{
    public function render()
    {
        $students = User::where('role', 'siswa')
            ->orderBy('nisn')
            ->get();

        $books = Book::where('stock', '>', 0)
            ->orderBy('title')
            ->get();

        return view('livewire.loan.loan-process', compact('students', 'books'))
            ->layout('components.layouts.app', ['title' => 'Proses Peminjaman']);
    }
}
