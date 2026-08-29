<?php

namespace App\Livewire\User;

use App\Models\User;
use Livewire\Component;
use Livewire\WithPagination;

class UserList extends Component
{
    use WithPagination;

    public string $search = '';
    public string $roleFilter = '';
    public bool $showForm = false;
    public ?string $editId = null;

    public string $name = '';
    public string $email = '';
    public string $nisn = '';
    public string $role = 'siswa';
    public string $password = '';

    public function updatingSearch(): void
    {
        $this->resetPage();
    }

    public function updatingRoleFilter(): void
    {
        $this->resetPage();
    }

    protected array $rules = [
        'name' => 'required|string|max:255',
        'email' => 'required|email|max:255|unique:users,email',
        'nisn' => 'nullable|string|max:255',
        'role' => 'required|in:admin,pustakawan,siswa',
        'password' => 'required|string|min:6',
    ];

    public function openForm(): void
    {
        $this->resetForm();
        $this->showForm = true;
    }

    public function resetForm(): void
    {
        $this->editId = null;
        $this->name = '';
        $this->email = '';
        $this->nisn = '';
        $this->role = 'siswa';
        $this->password = '';
        $this->resetValidation();
        $this->showForm = false;
    }

    public function save(): void
    {
        if ($this->editId) {
            $this->validate([
                'name' => 'required|string|max:255',
                'email' => 'required|email|max:255|unique:users,email,' . $this->editId,
                'nisn' => 'nullable|string|max:255',
                'role' => 'required|in:admin,pustakawan,siswa',
            ]);

            $user = User::findOrFail($this->editId);
            $user->update([
                'name' => $this->name,
                'email' => $this->email,
                'nisn' => $this->nisn ?: null,
                'role' => $this->role,
            ]);

            if ($this->password) {
                $user->update(['password' => bcrypt($this->password)]);
            }

            session()->flash('success', 'Pengguna berhasil diperbarui.');
        } else {
            $this->validate();

            User::create([
                'name' => $this->name,
                'email' => $this->email,
                'nisn' => $this->nisn ?: null,
                'role' => $this->role,
                'password' => bcrypt($this->password),
            ]);

            session()->flash('success', 'Pengguna berhasil ditambahkan.');
        }

        $this->resetForm();
    }

    public function edit(string $id): void
    {
        $user = User::findOrFail($id);
        $this->editId = $user->id;
        $this->name = $user->name;
        $this->email = $user->email;
        $this->nisn = $user->nisn ?? '';
        $this->role = $user->role;
        $this->password = '';
        $this->showForm = true;
    }

    public function render()
    {
        $users = User::query()
            ->when($this->search, function ($q) {
                $q->where('name', 'like', "%{$this->search}%")
                  ->orWhere('email', 'like', "%{$this->search}%")
                  ->orWhere('nisn', 'like', "%{$this->search}%");
            })
            ->when($this->roleFilter, function ($q) {
                $q->where('role', $this->roleFilter);
            })
            ->latest()
            ->paginate(15);

        return view('livewire.user.user-list', compact('users'))
            ->layout('components.layouts.app', ['title' => 'Manajemen Pengguna']);
    }
}
