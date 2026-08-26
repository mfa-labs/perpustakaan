<?php

namespace App\Livewire\Category;

use App\Models\Category;
use Livewire\Component;

class CategoryList extends Component
{
    public string $name = '';
    public string $description = '';
    public ?string $editId = null;
    public bool $showForm = false;
    public string $deleteId = '';
    public bool $showDeleteModal = false;

    protected array $rules = [
        'name' => 'required|string|max:255',
        'description' => 'nullable|string|max:500',
    ];

    protected array $messages = [
        'name.required' => 'Nama kategori wajib diisi.',
    ];

    public function resetForm(): void
    {
        $this->name = '';
        $this->description = '';
        $this->editId = null;
        $this->showForm = false;
        $this->resetValidation();
    }

    public function openForm(?string $id = null): void
    {
        $this->resetForm();
        if ($id) {
            $cat = Category::findOrFail($id);
            $this->editId = $cat->id;
            $this->name = $cat->name;
            $this->description = $cat->description ?? '';
        }
        $this->showForm = true;
    }

    public function save(): void
    {
        $this->validate();

        if ($this->editId) {
            Category::findOrFail($this->editId)->update([
                'name' => $this->name,
                'description' => $this->description ?: null,
            ]);
            session()->flash('success', 'Kategori berhasil diperbarui.');
        } else {
            Category::create([
                'name' => $this->name,
                'description' => $this->description ?: null,
            ]);
            session()->flash('success', 'Kategori berhasil ditambahkan.');
        }

        $this->resetForm();
    }

    public function confirmDelete(string $id): void
    {
        $this->deleteId = $id;
        $this->showDeleteModal = true;
    }

    public function delete(): void
    {
        Category::findOrFail($this->deleteId)->delete();
        $this->showDeleteModal = false;
        $this->deleteId = '';
        session()->flash('success', 'Kategori berhasil dihapus.');
    }

    public function render()
    {
        $categories = Category::withCount('books')->orderBy('name')->paginate(10);

        return view('livewire.category.category-list', compact('categories'))
            ->layout('components.layouts.app', ['title' => 'Manajemen Kategori']);
    }
}
