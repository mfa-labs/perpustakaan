<?php

namespace App\Livewire\Auth;

use App\Models\User;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Hash;
use Livewire\Component;

class Register extends Component
{
    public string $nisn = '';
    public string $name = '';
    public string $email = '';
    public string $password = '';
    public string $password_confirmation = '';

    protected array $rules = [
        'nisn' => 'required|string|max:20|unique:users,nisn',
        'name' => 'required|string|max:255',
        'email' => 'required|email|unique:users,email',
        'password' => 'required|string|min:6|confirmed',
    ];

    public function register(): void
    {
        $this->validate();

        $user = User::create([
            'nisn' => $this->nisn,
            'name' => $this->name,
            'email' => $this->email,
            'password' => Hash::make($this->password),
            'role' => 'siswa',
        ]);

        Auth::login($user);

        redirect()->route('siswa.dashboard');
    }

    public function render()
    {
        return view('livewire.auth.register')->layout('components.layouts.guest', ['title' => 'Daftar — Perpustakaan']);
    }
}
