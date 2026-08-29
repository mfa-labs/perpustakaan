<?php

namespace App\Livewire\Fine;

use App\Models\Fine;
use Livewire\Component;

class FineProcess extends Component
{
    public string $fineId = '';
    public ?Fine $fine = null;
    public string $error = '';
    public bool $showConfirmModal = false;

    public function searchFine(): void
    {
        $this->error = '';
        $this->fine = null;

        if (empty($this->fineId)) {
            $this->error = 'Masukkan ID denda.';
            return;
        }

        $fine = Fine::with(['user', 'loan.book'])
            ->where('id', $this->fineId)
            ->where('paid', false)
            ->first();

        if (!$fine) {
            $this->error = 'Denda belum lunas tidak ditemukan.';
            return;
        }

        $this->fine = $fine;
    }

    public function confirmPay(): void
    {
        $this->showConfirmModal = true;
    }

    public function processPay()
    {
        if (!$this->fine) return;

        Fine::findOrFail($this->fine->id)->update([
            'paid' => true,
            'paid_at' => now(),
        ]);

        $this->showConfirmModal = false;
        session()->flash('success', 'Denda berhasil ditandai lunas.');

        $route = auth()->user()->isAdmin() ? 'admin.fines.index' : 'pustakawan.fines.index';
        return redirect()->route($route);
    }

    public function render()
    {
        return view('livewire.fine.fine-process')
            ->layout('components.layouts.app', ['title' => 'Proses Pembayaran Denda']);
    }
}
