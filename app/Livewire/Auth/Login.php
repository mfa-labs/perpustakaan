<?php

namespace App\Livewire\Auth;

use Illuminate\Support\Facades\Auth;
use Livewire\Component;

class Login extends Component
{
    public string $credentials = '';
    public string $password = '';
    public bool $remember = false;

    public function login(): void
    {
        $this->validate([
            'credentials' => 'required',
            'password' => 'required',
        ]);

        $field = filter_var($this->credentials, FILTER_VALIDATE_EMAIL) ? 'email' : 'nisn';
        $creds = [$field => $this->credentials, 'password' => $this->password];

        if (!Auth::attempt($creds, $this->remember)) {
            $this->addError('credentials', 'NISN/email atau password salah.');
            return;
        }

        session()->regenerate();

        $user = Auth::user();

        match ($user->role) {
            'admin' => redirect()->route('admin.dashboard'),
            'pustakawan' => redirect()->route('pustakawan.dashboard'),
            default => redirect()->route('siswa.dashboard'),
        };
    }

    public function render()
    {
        return view('livewire.auth.login')->layout('components.layouts.guest', ['title' => 'Login — Perpustakaan']);
    }
}
