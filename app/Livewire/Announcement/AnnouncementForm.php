<?php

namespace App\Livewire\Announcement;

use App\Models\Announcement;
use Livewire\Component;

class AnnouncementForm extends Component
{
    public ?int $announcementId = null;
    public string $title = '';
    public string $content = '';
    public bool $is_published = false;

    protected array $rules = [
        'title' => 'required|string|max:255',
        'content' => 'required|string',
        'is_published' => 'boolean',
    ];

    protected array $messages = [
        'title.required' => 'Judul pengumuman wajib diisi',
        'content.required' => 'Isi pengumuman wajib diisi',
    ];

    public function mount(?int $id = null): void
    {
        if ($id) {
            $item = Announcement::findOrFail($id);
            $this->announcementId = $item->id;
            $this->title = $item->title;
            $this->content = $item->content;
            $this->is_published = $item->is_published;
        }
    }

    public function save()
    {
        $this->validate();

        $data = [
            'title' => $this->title,
            'content' => $this->content,
            'is_published' => $this->is_published,
            'published_at' => $this->is_published ? now() : null,
        ];

        if ($this->announcementId) {
            Announcement::findOrFail($this->announcementId)->update($data);
            session()->flash('success', 'Pengumuman berhasil diperbarui.');
        } else {
            Announcement::create($data);
            session()->flash('success', 'Pengumuman berhasil ditambahkan.');
        }

        return redirect()->route('admin.announcements.index');
    }

    public function render()
    {
        return view('livewire.announcement.announcement-form')
            ->layout('components.layouts.app', ['title' => $this->announcementId ? 'Edit Pengumuman' : 'Tambah Pengumuman']);
    }
}
