<?php

namespace App\Livewire\Category;

use App\Models\Category;
use Livewire\Component;

class CategoryList extends Component
{
    public function render()
    {
        $categories = Category::withCount('books')->orderBy('name')->paginate(10);

        return view('livewire.category.category-list', compact('categories'))
            ->layout('components.layouts.app', ['title' => 'Manajemen Kategori']);
    }
}
