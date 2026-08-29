<?php

namespace App\Livewire\PublicPage;

use App\Models\Announcement;
use Livewire\Component;
use Livewire\WithPagination;

class Pengumuman extends Component
{
    use WithPagination;

    public function render()
    {
        $announcements = Announcement::published()
            ->latest('published_at')
            ->paginate(10);

        return view('livewire.public-page.pengumuman', compact('announcements'))
            ->layout('components.layouts.public', ['title' => 'Pengumuman']);
    }
}
