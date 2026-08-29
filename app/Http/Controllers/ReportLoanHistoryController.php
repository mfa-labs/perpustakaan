<?php

namespace App\Http\Controllers;

use App\Models\Loan;
use Illuminate\Http\Request;

class ReportLoanHistoryController extends Controller
{
    public function index(Request $request)
    {
        $view = $request->get('view', 'all');
        $dateFrom = $request->get('date_from', '');
        $dateTo = $request->get('date_to', '');
        $search = $request->get('search', '');

        $query = Loan::with(['user', 'book.category']);

        if ($search) {
            $query->where(function ($q) use ($search) {
                $q->whereHas('user', fn($u) => $u->where('name', 'like', "%{$search}%")
                    ->orWhere('nisn', 'like', "%{$search}%"))
                    ->orWhereHas('book', fn($b) => $b->where('title', 'like', "%{$search}%"));
            });
        }

        if ($dateFrom) {
            $query->where('loan_date', '>=', $dateFrom);
        }
        if ($dateTo) {
            $query->where('loan_date', '<=', $dateTo);
        }

        $data = match ($view) {
            'per-buku' => $this->perBuku($query),
            'per-hari' => $this->perHari($query),
            'per-siswa' => $this->perSiswa($query),
            default => $this->allLoans($query),
        };

        $stats = $this->getStats($dateFrom, $dateTo);

        return view('report.loan-history', compact('data', 'view', 'dateFrom', 'dateTo', 'search', 'stats'));
    }

    public function export(Request $request)
    {
        $view = $request->get('view', 'all');
        $dateFrom = $request->get('date_from', '');
        $dateTo = $request->get('date_to', '');
        $search = $request->get('search', '');

        $query = Loan::with(['user', 'book.category']);

        if ($search) {
            $query->where(function ($q) use ($search) {
                $q->whereHas('user', fn($u) => $u->where('name', 'like', "%{$search}%")
                    ->orWhere('nisn', 'like', "%{$search}%"))
                    ->orWhereHas('book', fn($b) => $b->where('title', 'like', "%{$search}%"));
            });
        }

        if ($dateFrom) {
            $query->where('loan_date', '>=', $dateFrom);
        }
        if ($dateTo) {
            $query->where('loan_date', '<=', $dateTo);
        }

        $filename = "riwayat-peminjaman-{$view}-{$dateFrom}-sd-{$dateTo}.csv";

        $callback = function () use ($view, $query) {
            $handle = fopen('php://output', 'w');

            match ($view) {
                'per-buku' => $this->exportPerBuku($handle, $query),
                'per-hari' => $this->exportPerHari($handle, $query),
                'per-siswa' => $this->exportPerSiswa($handle, $query),
                default => $this->exportAll($handle, $query),
            };

            fclose($handle);
        };

        return response()->stream($callback, 200, [
            'Content-Type' => 'text/csv',
            'Content-Disposition' => "attachment; filename=\"{$filename}\"",
        ]);
    }

    private function allLoans($query)
    {
        return $query->latest()->paginate(20);
    }

    private function perBuku($query)
    {
        $loans = $query->get();
        $grouped = $loans->groupBy('book_id');

        $result = [];
        foreach ($grouped as $bookId => $bookLoans) {
            $book = $bookLoans->first()->book;
            $result[] = [
                'book' => $book,
                'total' => $bookLoans->count(),
                'active' => $bookLoans->where('status', 'active')->count(),
                'returned' => $bookLoans->where('status', 'returned')->count(),
                'overdue' => $bookLoans->filter(fn($l) => $l->status === 'active' && $l->due_date->isPast())->count(),
            ];
        }

        return collect($result)->sortByDesc('total')->values();
    }

    private function perHari($query)
    {
        $loans = $query->get();
        $grouped = $loans->groupBy(fn($l) => $l->loan_date->format('Y-m-d'));

        $result = [];
        foreach ($grouped as $date => $dayLoans) {
            $result[] = [
                'date' => $date,
                'total' => $dayLoans->count(),
                'returned' => $dayLoans->where('status', 'returned')->count(),
                'overdue' => $dayLoans->filter(fn($l) => $l->status === 'active' && $l->due_date->isPast())->count(),
            ];
        }

        return collect($result)->sortByDesc('date')->values();
    }

    private function perSiswa($query)
    {
        $loans = $query->get();
        $grouped = $loans->groupBy('user_id');

        $result = [];
        foreach ($grouped as $userId => $userLoans) {
            $user = $userLoans->first()->user;
            $result[] = [
                'user' => $user,
                'total' => $userLoans->count(),
                'active' => $userLoans->where('status', 'active')->count(),
                'returned' => $userLoans->where('status', 'returned')->count(),
                'overdue' => $userLoans->filter(fn($l) => $l->status === 'active' && $l->due_date->isPast())->count(),
            ];
        }

        return collect($result)->sortByDesc('total')->values();
    }

    private function getStats(?string $dateFrom, ?string $dateTo): array
    {
        $query = Loan::query();
        if ($dateFrom) $query->where('loan_date', '>=', $dateFrom);
        if ($dateTo) $query->where('loan_date', '<=', $dateTo);

        $total = (clone $query)->count();
        $active = (clone $query)->where('status', 'active')->count();
        $returned = (clone $query)->where('status', 'returned')->count();
        $overdue = (clone $query)->where('status', 'active')->where('due_date', '<', now())->count();

        return compact('total', 'active', 'returned', 'overdue');
    }

    private function exportAll($handle, $query): void
    {
        fputcsv($handle, ['ID', 'Siswa', 'NISN', 'Buku', 'Kategori', 'Tgl Pinjam', 'Jatuh Tempo', 'Tgl Kembali', 'Status', 'Denda']);
        $query->latest()->get()->each(function ($loan) use ($handle) {
            $status = $loan->status === 'returned' ? 'Dikembalikan' : ($loan->isOverdue() ? 'Terlambat' : 'Aktif');
            $fine = $loan->fine ? $loan->fine->amount : 0;
            fputcsv($handle, [
                $loan->id,
                $loan->user->name,
                $loan->user->nisn,
                $loan->book->title,
                $loan->book->category->name ?? '-',
                $loan->loan_date->format('d M Y'),
                $loan->due_date->format('d M Y'),
                $loan->return_date ? $loan->return_date->format('d M Y') : '-',
                $status,
                $fine > 0 ? 'Rp ' . number_format($fine, 0, ',', '.') : '-',
            ]);
        });
    }

    private function exportPerBuku($handle, $query): void
    {
        fputcsv($handle, ['Buku', 'Kategori', 'Total Dipinjam', 'Masih Aktif', 'Dikembalikan', 'Terlambat']);
        $this->perBuku($query)->each(function ($row) use ($handle) {
            fputcsv($handle, [
                $row['book']->title,
                $row['book']->category->name ?? '-',
                $row['total'],
                $row['active'],
                $row['returned'],
                $row['overdue'],
            ]);
        });
    }

    private function exportPerHari($handle, $query): void
    {
        fputcsv($handle, ['Tanggal', 'Jumlah Pinjam', 'Dikembalikan', 'Terlambat']);
        $this->perHari($query)->each(function ($row) use ($handle) {
            fputcsv($handle, [
                $row['date'],
                $row['total'],
                $row['returned'],
                $row['overdue'],
            ]);
        });
    }

    private function exportPerSiswa($handle, $query): void
    {
        fputcsv($handle, ['Siswa', 'NISN', 'Total Pinjam', 'Masih Aktif', 'Dikembalikan', 'Terlambat']);
        $this->perSiswa($query)->each(function ($row) use ($handle) {
            fputcsv($handle, [
                $row['user']->name,
                $row['user']->nisn,
                $row['total'],
                $row['active'],
                $row['returned'],
                $row['overdue'],
            ]);
        });
    }
}
