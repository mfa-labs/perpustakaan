<?php

namespace App\Livewire\PublicPage;

use App\Models\Announcement;
use Livewire\Component;

class AnnouncementDetail extends Component
{
    public $announcement;

    public function mount(int $id): void
    {
        $this->announcement = Announcement::published()->findOrFail($id);
    }

    public function render()
    {
        return view('livewire.public-page.announcement-detail')
            ->layout('components.layouts.public', ['title' => $this->announcement->title]);
    }
}
