<?php

namespace App\Livewire\PublicPage;

use App\Models\Setting;
use Livewire\Component;

class Profil extends Component
{
    public $sections = [];
    public string $libraryName = '';
    public string $schoolName = '';

    public function mount(): void
    {
        $this->libraryName = Setting::getValue('library_name', 'Perpustakaan');
        $this->schoolName = Setting::getValue('school_name', 'Sekolah');

        $raw = Setting::getValue('about_content', '');
        $this->sections = $this->parseAbout($raw);
    }

    private function parseAbout(string $markdown): array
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
                    'type' => $this->getType($title),
                    'icon' => $this->getIcon($title),
                    'content' => [],
                ];
            } elseif (str_starts_with($line, '## ')) {
                // skip main heading
            } elseif ($currentSection && !empty($line)) {
                $currentSection['content'][] = $line;
            }
        }

        if ($currentSection) {
            $sections[] = $currentSection;
        }

        return array_filter($sections);
    }

    private function getType(string $title): string
    {
        $title = strtolower($title);
        if (str_contains($title, 'visi')) return 'visi';
        if (str_contains($title, 'misi')) return 'misi';
        if (str_contains($title, 'sejarah')) return 'sejarah';
        if (str_contains($title, 'fasilitas')) return 'fasilitas';
        if (str_contains($title, 'koleksi')) return 'koleksi';
        if (str_contains($title, 'staf')) return 'staf';
        if (str_contains($title, 'kontak')) return 'kontak';
        return 'other';
    }

    private function getIcon(string $title): string
    {
        $title = strtolower($title);
        if (str_contains($title, 'visi')) return '🎯';
        if (str_contains($title, 'misi')) return '🚀';
        if (str_contains($title, 'sejarah')) return '📜';
        if (str_contains($title, 'fasilitas')) return '🏢';
        if (str_contains($title, 'koleksi')) return '📚';
        if (str_contains($title, 'staf')) return '👥';
        if (str_contains($title, 'kontak')) return '📞';
        return '📌';
    }

    public function render()
    {
        return view('livewire.public-page.profil')
            ->layout('components.layouts.public', ['title' => 'Profil Perpustakaan']);
    }
}
