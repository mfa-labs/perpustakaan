<?php

namespace App\Livewire\Announcement;

use App\Models\Announcement;
use Livewire\Component;
use Livewire\WithPagination;

class AnnouncementList extends Component
{
    use WithPagination;

    public string $search = '';

    public function updatingSearch(): void
    {
        $this->resetPage();
    }

    public function togglePublish(int $id): void
    {
        $item = Announcement::findOrFail($id);
        $item->update([
            'is_published' => !$item->is_published,
            'published_at' => !$item->is_published ? now() : null,
        ]);
        session()->flash('success', $item->is_published ? 'Pengumuman dipublikasikan.' : 'Pengumuman diarsipkan.');
    }

    public function delete(int $id): void
    {
        Announcement::findOrFail($id)->delete();
        session()->flash('success', 'Pengumuman berhasil dihapus.');
    }

    public function render()
    {
        $announcements = Announcement::query()
            ->when($this->search, function ($q) {
                $q->where('title', 'like', "%{$this->search}%")
                  ->orWhere('content', 'like', "%{$this->search}%");
            })
            ->latest()
            ->paginate(10);

        return view('livewire.announcement.announcement-list', compact('announcements'))
            ->layout('components.layouts.app', ['title' => 'Pengumuman']);
    }
}
