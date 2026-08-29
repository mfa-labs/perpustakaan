<?php

namespace App\Livewire\GuestBook;

use App\Models\GuestBook;
use App\Models\Setting;
use Livewire\Component;

class GuestBookForm extends Component
{
    public string $name = '';
    public string $email = '';
    public string $subject = '';
    public string $message = '';

    protected array $rules = [
        'name' => 'required|string|max:255',
        'email' => 'required|email|max:255',
        'subject' => 'required|string|max:255',
        'message' => 'required|string|max:1000',
    ];

    protected array $messages = [
        'name.required' => 'Nama wajib diisi.',
        'email.required' => 'Email wajib diisi.',
        'email.email' => 'Format email tidak valid.',
        'subject.required' => 'Subjek wajib diisi.',
        'message.required' => 'Pesan wajib diisi.',
    ];

    public function submit(): void
    {
        $this->validate();

        GuestBook::create([
            'name' => $this->name,
            'school_class' => null,
            'visit_type' => 'saran',
            'message' => "[{$this->subject}] {$this->message}",
            'is_approved' => false,
        ]);

        session()->flash('success', 'Terima kasih! Pesan kamu sudah dikirim dan menunggu persetujuan admin.');

        $this->reset(['name', 'email', 'subject', 'message']);
    }

    public function render()
    {
        $settings = [
            'school_name' => Setting::getValue('school_name', 'SMP Negeri 1 Jakarta'),
            'library_name' => Setting::getValue('library_name', 'Perpustakaan Pustaka Jaya'),
            'address' => Setting::getValue('address', 'Jl. Pendidikan No. 123, Jakarta Selatan'),
            'phone' => Setting::getValue('phone', '(021) 1234-5678'),
            'email' => Setting::getValue('email', 'perpustakaan@smpn1jakarta.sch.id'),
            'opening_hours_weekday' => Setting::getValue('opening_hours_weekday', '07.00 - 15.00'),
            'opening_hours_saturday' => Setting::getValue('opening_hours_saturday', '07.00 - 12.00'),
        ];

        return view('livewire.guest-book.guest-book-form', compact('settings'))
            ->layout('components.layouts.public', ['title' => 'Hubungi Kami']);
    }
}
