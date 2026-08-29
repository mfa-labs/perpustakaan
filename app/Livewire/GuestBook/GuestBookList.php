<?php

namespace App\Livewire\GuestBook;

use App\Models\GuestBook;
use Livewire\Component;
use Livewire\WithPagination;

class GuestBookList extends Component
{
    use WithPagination;

    public string $search = '';
    public string $typeFilter = '';
    public string $statusFilter = '';

    public function updatingSearch(): void
    {
        $this->resetPage();
    }

    public function updatingTypeFilter(): void
    {
        $this->resetPage();
    }

    public function updatingStatusFilter(): void
    {
        $this->resetPage();
    }

    public function approve(string $id): void
    {
        GuestBook::findOrFail($id)->update(['is_approved' => true]);
        session()->flash('success', 'Pesan berhasil disetujui.');
    }

    public function reject(string $id): void
    {
        GuestBook::findOrFail($id)->update(['is_approved' => false]);
        session()->flash('success', 'Pesan berhasil ditolak.');
    }

    public function render()
    {
        $guestBooks = GuestBook::query()
            ->when($this->search, function ($q) {
                $q->where('name', 'like', "%{$this->search}%")
                  ->orWhere('message', 'like', "%{$this->search}%");
            })
            ->when($this->typeFilter, function ($q) {
                $q->where('visit_type', $this->typeFilter);
            })
            ->when($this->statusFilter !== '', function ($q) {
                $q->where('is_approved', $this->statusFilter === 'approved');
            })
            ->latest()
            ->paginate(10);

        return view('livewire.guest-book.guest-book-list', compact('guestBooks'))
            ->layout('components.layouts.app', ['title' => 'Buku Tamu']);
    }
}
