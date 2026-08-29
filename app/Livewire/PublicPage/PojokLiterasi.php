<?php

namespace App\Livewire\PublicPage;

use App\Models\LiteraryWork;
use Livewire\Component;
use Livewire\WithPagination;

class PojokLiterasi extends Component
{
    use WithPagination;

    public string $search = '';
    public ?string $category = null;

    public function updatingSearch(): void
    {
        $this->resetPage();
    }

    public function updatingCategory(): void
    {
        $this->resetPage();
    }

    public function render()
    {
        $works = LiteraryWork::approved()
            ->when($this->search, function ($q) {
                $q->where(function ($sub) {
                    $sub->where('title', 'like', "%{$this->search}%")
                        ->orWhere('author_name', 'like', "%{$this->search}%");
                });
            })
            ->when($this->category, function ($q) {
                $q->where('category', $this->category);
            })
            ->latest('published_at')
            ->paginate(12);

        $featuredWorks = LiteraryWork::approved()->featured()->latest('published_at')->limit(3)->get();

        return view('livewire.public-page.pojok-literasi', compact('works', 'featuredWorks'))
            ->layout('components.layouts.public', ['title' => 'Pojok Literasi']);
    }
}
