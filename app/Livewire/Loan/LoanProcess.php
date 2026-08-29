<?php

namespace App\Livewire\Loan;

use App\Models\Book;
use App\Models\Loan;
use App\Models\Setting;
use App\Models\User;
use Livewire\Component;

class LoanProcess extends Component
{
    public string $searchNisn = '';
    public ?User $siswa = null;
    public ?int $bookId = null;
    public string $error = '';

    public array $activeLoans = [];
    public int $borrowedCount = 0;
    public array $studentResults = [];
    public bool $showResults = false;

    protected array $rules = [
        'siswa' => 'required',
        'bookId' => 'required|exists:books,id',
    ];

    public function updatedSearchNisn(): void
    {
        $this->siswa = null;
        $this->activeLoans = [];
        $this->borrowedCount = 0;
        $this->error = '';
        $this->showResults = false;

        if (strlen($this->searchNisn) >= 2) {
            $exact = User::where('nisn', $this->searchNisn)
                ->where('role', 'siswa')
                ->first();

            if ($exact) {
                $this->selectStudent($exact->id);
                return;
            }

            $this->studentResults = User::where('role', 'siswa')
                ->where(function ($q) {
                    $q->where('nisn', 'like', "%{$this->searchNisn}%")
                      ->orWhere('name', 'like', "%{$this->searchNisn}%");
                })
                ->limit(10)
                ->get()
                ->map(fn($u) => ['id' => $u->id, 'name' => $u->name, 'nisn' => $u->nisn, 'email' => $u->email])
                ->toArray();
            $this->showResults = count($this->studentResults) > 0;
        } else {
            $this->studentResults = [];
        }
    }

    public function selectStudent(int $userId): void
    {
        $this->siswa = User::find($userId);
        $this->studentResults = [];
        $this->showResults = false;

        if ($this->siswa) {
            $this->searchNisn = $this->siswa->nisn;
            $this->activeLoans = $this->siswa->loans()
                ->where('status', 'active')
                ->with('book')
                ->get()
                ->toArray();
            $this->borrowedCount = count($this->activeLoans);
        }
    }

    public function updatedBookId(): void
    {
        $this->error = '';
    }

    public function processLoan()
    {
        $this->error = '';

        if (!$this->siswa) {
            $this->error = 'Siswa tidak ditemukan.';
            return;
        }

        if (!$this->bookId) {
            $this->error = 'Pilih buku yang akan dipinjam.';
            return;
        }

        $maxBorrow = (int) Setting::getValue('max_borrow', 3);
        if ($this->borrowedCount >= $maxBorrow) {
            $this->error = "Siswa sudah meminjam {$maxBorrow} buku (maksimal).";
            return;
        }

        $book = Book::find($this->bookId);
        if ($book->available_stock <= 0) {
            $this->error = 'Stok buku tidak tersedia.';
            return;
        }

        $loanDays = (int) Setting::getValue('loan_days', 7);
        $today = now()->toDateString();

        Loan::create([
            'user_id' => $this->siswa->id,
            'book_id' => $this->bookId,
            'loan_date' => $today,
            'due_date' => now()->addDays($loanDays)->toDateString(),
            'status' => 'active',
        ]);

        session()->flash('success', "Peminjaman berhasil. Buku harus dikembalikan sebelum " . now()->addDays($loanDays)->format('d M Y') . ".");

        $route = auth()->user()->isAdmin() ? 'admin.loans.index' : 'pustakawan.loans.index';
        return redirect()->route($route);
    }

    public function render()
    {
        $books = Book::where('stock', '>', 0)
            ->orderBy('title')
            ->get();

        return view('livewire.loan.loan-process', compact('books'))
            ->layout('components.layouts.app', ['title' => 'Proses Peminjaman']);
    }
}
