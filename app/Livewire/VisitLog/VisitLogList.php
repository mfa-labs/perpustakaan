<?php

namespace App\Livewire\VisitLog;

use App\Models\VisitLog;
use Livewire\Component;
use Livewire\WithPagination;

class VisitLogList extends Component
{
    use WithPagination;

    public string $search = '';

    public function updatingSearch(): void
    {
        $this->resetPage();
    }

    public function checkOut(string $id): void
    {
        VisitLog::findOrFail($id)->update(['exit_time' => now()]);
        session()->flash('success', 'Check-out berhasil.');
    }

    public function render()
    {
        $logs = VisitLog::query()
            ->when($this->search, function ($q) {
                $q->where('name', 'like', "%{$this->search}%")
                  ->orWhere('nisn', 'like', "%{$this->search}%");
            })
            ->latest('entry_time')
            ->paginate(15);

        return view('livewire.visit-log.visit-log-list', compact('logs'))
            ->layout('components.layouts.app', ['title' => 'Log Kunjungan']);
    }
}
