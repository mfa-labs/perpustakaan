<?php

namespace App\Livewire\LiteraryWork;

use App\Models\LiteraryWork;
use Illuminate\Support\Str;
use Livewire\Component;

class LiteraryWorkForm extends Component
{
    public ?int $workId = null;
    public string $author_name = '';
    public string $author_class = '';
    public string $title = '';
    public string $category = 'cerpen';
    public string $content = '';
    public string $excerpt = '';
    public bool $is_approved = false;
    public bool $is_featured = false;

    protected array $rules = [
        'author_name' => 'required|string|max:255',
        'author_class' => 'nullable|string|max:100',
        'title' => 'required|string|max:255',
        'category' => 'required|in:cerpen,puisi,esai,review_buku,artikel,lainnya',
        'content' => 'required|string',
        'excerpt' => 'nullable|string|max:500',
        'is_approved' => 'boolean',
        'is_featured' => 'boolean',
    ];

    protected array $messages = [
        'author_name.required' => 'Nama penulis wajib diisi',
        'title.required' => 'Judul karya wajib diisi',
        'content.required' => 'Isi karya wajib diisi',
    ];

    public function mount(?int $id = null): void
    {
        if ($id) {
            $work = LiteraryWork::findOrFail($id);
            $this->workId = $work->id;
            $this->author_name = $work->author_name;
            $this->author_class = $work->author_class ?? '';
            $this->title = $work->title;
            $this->category = $work->category;
            $this->content = $work->content;
            $this->excerpt = $work->excerpt ?? '';
            $this->is_approved = $work->is_approved;
            $this->is_featured = $work->is_featured;
        }
    }

    public function save()
    {
        $this->validate();

        $data = [
            'author_name' => $this->author_name,
            'author_class' => $this->author_class,
            'title' => $this->title,
            'category' => $this->category,
            'content' => $this->content,
            'excerpt' => $this->excerpt ?: Str::limit(strip_tags($this->content), 150),
            'is_approved' => $this->is_approved,
            'is_featured' => $this->is_featured,
        ];

        if ($this->is_approved && !$this->workId) {
            $data['published_at'] = now();
        }

        if ($this->workId) {
            LiteraryWork::findOrFail($this->workId)->update($data);
            session()->flash('success', 'Karya berhasil diperbarui.');
        } else {
            LiteraryWork::create($data);
            session()->flash('success', 'Karya berhasil ditambahkan.');
        }

        return redirect()->route('admin.literary-works.index');
    }

    public function render()
    {
        return view('livewire.literary-work.literary-work-form')
            ->layout('components.layouts.app', ['title' => $this->workId ? 'Edit Karya' : 'Tambah Karya']);
    }
}
