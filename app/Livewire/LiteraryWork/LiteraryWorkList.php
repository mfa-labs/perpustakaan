<?php

namespace App\Livewire\LiteraryWork;

use App\Models\LiteraryWork;
use Livewire\Component;
use Livewire\WithPagination;

class LiteraryWorkList extends Component
{
    use WithPagination;

    public string $search = '';
    public string $categoryFilter = '';
    public string $statusFilter = '';

    public function updatingSearch(): void
    {
        $this->resetPage();
    }

    public function updatingCategoryFilter(): void
    {
        $this->resetPage();
    }

    public function updatingStatusFilter(): void
    {
        $this->resetPage();
    }

    public function approve(int $id): void
    {
        LiteraryWork::findOrFail($id)->update([
            'is_approved' => true,
            'published_at' => now(),
        ]);
        session()->flash('success', 'Karya berhasil disetujui dan dipublikasikan.');
    }

    public function reject(int $id): void
    {
        LiteraryWork::findOrFail($id)->update([
            'is_approved' => false,
            'published_at' => null,
        ]);
        session()->flash('success', 'Karya berhasil ditolak.');
    }

    public function toggleFeatured(int $id): void
    {
        $work = LiteraryWork::findOrFail($id);
        $work->update(['is_featured' => !$work->is_featured]);
        session()->flash('success', $work->is_featured ? 'Karya ditandai sebagai unggulan.' : 'Karya dihapus dari unggulan.');
    }

    public function delete(int $id): void
    {
        LiteraryWork::findOrFail($id)->delete();
        session()->flash('success', 'Karya berhasil dihapus.');
    }

    public function render()
    {
        $works = LiteraryWork::with('user:id,name')
            ->when($this->search, function ($q) {
                $q->where(function ($sub) {
                    $sub->where('title', 'like', "%{$this->search}%")
                        ->orWhere('author_name', 'like', "%{$this->search}%");
                });
            })
            ->when($this->categoryFilter, function ($q) {
                $q->where('category', $this->categoryFilter);
            })
            ->when($this->statusFilter !== '', function ($q) {
                $q->where('is_approved', $this->statusFilter === 'approved');
            })
            ->latest()
            ->paginate(10);

        return view('livewire.literary-work.literary-work-list', compact('works'))
            ->layout('components.layouts.app', ['title' => 'Kelola Karya Sastra']);
    }
}
