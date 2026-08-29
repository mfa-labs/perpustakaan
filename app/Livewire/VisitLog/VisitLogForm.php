<?php

namespace App\Livewire\VisitLog;

use App\Models\VisitLog;
use Livewire\Component;

class VisitLogForm extends Component
{
    public string $tab = 'siswa';

    public string $nisn = '';

    public string $name = '';
    public string $institution = '';

    public string $keterangan = '';

    public function checkIn(): void
    {
        if ($this->tab === 'siswa') {
            $this->validate(['nisn' => 'required|string|max:255']);

            $user = \App\Models\User::where('nisn', $this->nisn)->first();
            $name = $user ? $user->name : 'Siswa NISN ' . $this->nisn;

            VisitLog::create([
                'name' => $name,
                'nisn' => $this->nisn,
                'entry_time' => now(),
                'keterangan' => $this->keterangan ?: null,
            ]);

            session()->flash('success', "Check-in berhasil! Selamat datang {$name}.");
            $this->reset(['nisn', 'keterangan']);
        } else {
            $this->validate([
                'name' => 'required|string|max:255',
                'institution' => 'nullable|string|max:255',
            ]);

            VisitLog::create([
                'name' => $this->name,
                'institution' => $this->institution ?: null,
                'entry_time' => now(),
                'keterangan' => $this->keterangan ?: null,
            ]);

            session()->flash('success', "Check-in berhasil! Selamat datang {$this->name}.");
            $this->reset(['name', 'institution', 'keterangan']);
        }
    }

    public function render()
    {
        return view('livewire.visit-log.visit-log-form')
            ->layout('components.layouts.visit-log', ['title' => 'Check-In Kunjungan']);
    }
}
