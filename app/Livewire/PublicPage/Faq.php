<?php

namespace App\Livewire\PublicPage;

use App\Models\Setting;
use Livewire\Component;

class Faq extends Component
{
    public $items = [];

    public function mount(): void
    {
        $raw = Setting::getValue('faq_content', '[]');
        $decoded = json_decode($raw, true);
        $this->items = is_array($decoded) ? $decoded : [];
    }

    public function render()
    {
        return view('livewire.public-page.faq')
            ->layout('components.layouts.public', ['title' => 'FAQ']);
    }
}
