<?php

namespace App\Livewire\PublicPage;

use App\Models\LiteraryWork;
use Illuminate\Support\Str;
use Livewire\Component;

class SubmitForm extends Component
{
    public string $author_name = '';
    public string $author_class = '';
    public string $title = '';
    public string $category = 'cerpen';
    public string $content = '';

    protected array $rules = [
        'author_name' => 'required|string|max:255',
        'author_class' => 'nullable|string|max:100',
        'title' => 'required|string|max:255',
        'category' => 'required|in:cerpen,puisi,esai,review_buku,artikel,lainnya',
        'content' => 'required|string',
    ];

    protected array $messages = [
        'author_name.required' => 'Nama penulis wajib diisi',
        'title.required' => 'Judul karya wajib diisi',
        'category.required' => 'Jenis karya wajib dipilih',
        'content.required' => 'Isi karya wajib diisi',
    ];

    public function submit()
    {
        $this->validate();

        LiteraryWork::create([
            'user_id' => auth()->id(),
            'title' => $this->title,
            'author_name' => $this->author_name,
            'author_class' => $this->author_class,
            'category' => $this->category,
            'content' => $this->content,
            'excerpt' => Str::limit(strip_tags($this->content), 150),
        ]);

        session()->flash('success', 'Karya berhasil dikirim! Akan ditinjau oleh admin sebelum dipublikasikan.');
        $this->reset();
    }

    public function render()
    {
        return view('livewire.public-page.submit-form')
            ->layout('components.layouts.public', ['title' => 'Kirim Karya']);
    }
}
