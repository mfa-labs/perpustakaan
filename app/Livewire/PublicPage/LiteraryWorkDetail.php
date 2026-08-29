<?php

namespace App\Livewire\PublicPage;

use App\Models\LiteraryWork;
use Livewire\Component;

class LiteraryWorkDetail extends Component
{
    public $work;

    public function mount(int $id): void
    {
        $this->work = LiteraryWork::approved()->findOrFail($id);
    }

    public function render()
    {
        return view('livewire.public-page.literary-work-detail')
            ->layout('components.layouts.public', ['title' => $this->work->title]);
    }
}
