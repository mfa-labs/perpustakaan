<?php

namespace App\Livewire\Profile;

use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Hash;
use Livewire\Component;

class ChangePassword extends Component
{
    public string $currentPassword = '';
    public string $password = '';
    public string $passwordConfirmation = '';

    protected array $rules = [
        'currentPassword' => 'required',
        'password' => 'required|string|min:8|confirmed',
    ];

    protected array $messages = [
        'currentPassword.required' => 'Password lama wajib diisi.',
        'password.required' => 'Password baru wajib diisi.',
        'password.min' => 'Password baru minimal 8 karakter.',
        'password.confirmed' => 'Konfirmasi password tidak cocok.',
    ];

    public function save(): void
    {
        $this->validate();

        $user = Auth::user();

        if (!Hash::check($this->currentPassword, $user->password)) {
            session()->flash('error', 'Password lama salah.');
            return;
        }

        $user->password = $this->password;
        $user->save();

        $this->currentPassword = '';
        $this->password = '';
        $this->passwordConfirmation = '';

        session()->flash('success', 'Password berhasil diganti.');
    }

    public function render()
    {
        return view('livewire.profile.change-password')
            ->layout('components.layouts.app', ['title' => 'Ganti Password']);
    }
}
