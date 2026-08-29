<?php

namespace App\Livewire\PublicPage;

use App\Models\Setting;
use Livewire\Component;

class Sop extends Component
{
    public $sections = [];

    public function mount(): void
    {
        $raw = Setting::getValue('sop_content', '');
        $this->sections = $this->parseSop($raw);
    }

    private function parseSop(string $markdown): array
    {
        if (empty($markdown)) return [];

        $sections = [];
        $currentSection = null;

        foreach (explode("\n", $markdown) as $line) {
            $line = trim($line);

            if (str_starts_with($line, '### ')) {
                $sections[] = $currentSection;
                $title = substr($line, 4);
                $currentSection = [
                    'title' => $title,
                    'icon' => $this->getIcon($title),
                    'items' => [],
                ];
            } elseif (str_starts_with($line, '## ')) {
                // skip main heading
            } elseif ($currentSection && !empty($line)) {
                $currentSection['items'][] = $line;
            }
        }

        if ($currentSection) {
            $sections[] = $currentSection;
        }

        return array_filter($sections);
    }

    private function getIcon(string $title): string
    {
        $title = strtolower($title);
        if (str_contains($title, 'peminjaman')) return '📖';
        if (str_contains($title, 'pengembalian')) return '🔄';
        if (str_contains($title, 'perpanjangan')) return '📅';
        if (str_contains($title, 'denda')) return '💰';
        if (str_contains($title, 'tata tertib')) return '📋';
        if (str_contains($title, 'jam') || str_contains($title, 'operasional')) return '🕐';
        return '📌';
    }

    public function render()
    {
        return view('livewire.public-page.sop')
            ->layout('components.layouts.public', ['title' => 'SOP Perpustakaan']);
    }
}
