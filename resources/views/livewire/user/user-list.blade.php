<div>
    <div class="flex justify-between items-center mb-6">
        <h1 class="text-2xl font-bold">Manajemen Pengguna</h1>
        <div class="flex gap-2">
            <a href="{{ route(auth()->user()->isAdmin() ? 'admin.users.import' : 'pustakawan.users.import') }}"
                class="bg-white border border-purple-500 text-purple-600 hover:bg-purple-50 font-bold py-2 px-4 rounded text-sm">
                Import Siswa CSV
            </a>
            <button wire:click="openForm" class="bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded text-sm">
                + Tambah Pengguna
            </button>
        </div>
    </div>

    @if(session('success'))
        <div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-4">{{ session('success') }}</div>
    @endif

    <!-- Filter -->
    <div class="bg-white p-4 rounded-lg shadow mb-4">
        <div class="flex flex-wrap gap-4">
            <div class="flex-1 min-w-[200px]">
                <input type="text" wire:model.live="search" placeholder="Cari nama, email, NISN..."
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>
            <div class="min-w-[150px]">
                <select wire:model.live="roleFilter" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                    <option value="">Semua Role</option>
                    <option value="admin">Admin</option>
                    <option value="pustakawan">Pustakawan</option>
                    <option value="siswa">Siswa</option>
                </select>
            </div>
        </div>
    </div>

    <!-- Form Modal -->
    @if($showForm)
        <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
            <div class="bg-white p-6 rounded-lg shadow-lg w-full max-w-md">
                <h3 class="text-lg font-bold mb-4">{{ $editId ? 'Edit Pengguna' : 'Tambah Pengguna' }}</h3>
                <form wire:submit.prevent="save">
                    <div class="space-y-3">
                        <div>
                            <label class="block text-sm font-medium text-gray-700 mb-1">Nama <span class="text-red-500">*</span></label>
                            <input type="text" wire:model="name" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500 @error('name') border-red-500 @enderror">
                            @error('name') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
                        </div>
                        <div>
                            <label class="block text-sm font-medium text-gray-700 mb-1">Email <span class="text-red-500">*</span></label>
                            <input type="email" wire:model="email" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500 @error('email') border-red-500 @enderror">
                            @error('email') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
                        </div>
                        <div>
                            <label class="block text-sm font-medium text-gray-700 mb-1">NISN</label>
                            <input type="text" wire:model="nisn" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                        </div>
                        <div>
                            <label class="block text-sm font-medium text-gray-700 mb-1">Role <span class="text-red-500">*</span></label>
                            <select wire:model="role" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                                <option value="siswa">Siswa</option>
                                <option value="pustakawan">Pustakawan</option>
                                <option value="admin">Admin</option>
                            </select>
                        </div>
                        <div>
                            <label class="block text-sm font-medium text-gray-700 mb-1">
                                Password <span class="text-red-500">*</span>
                                @if($editId) <span class="text-gray-400 text-xs">(kosongkan jika tidak diubah)</span> @endif
                            </label>
                            <input type="password" wire:model="password" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500 @error('password') border-red-500 @enderror">
                            @error('password') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
                        </div>
                    </div>
                    <div class="flex justify-end gap-2 mt-4">
                        <button type="button" wire:click="resetForm" class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</button>
                        <button type="submit" class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-700">Simpan</button>
                    </div>
                </form>
            </div>
        </div>
    @endif

    <!-- Table -->
    <div class="bg-white rounded-lg shadow overflow-hidden">
        <table class="w-full">
            <thead class="bg-gray-50">
                <tr>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Nama</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Email</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">NISN</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Role</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Aksi</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
                @forelse($users as $user)
                    <tr class="hover:bg-gray-50">
                        <td class="px-4 py-3 font-medium text-gray-900">{{ $user->name }}</td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $user->email }}</td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $user->nisn ?? '-' }}</td>
                        <td class="px-4 py-3 text-center">
                            @if($user->role === 'admin')
                                <span class="px-2 py-1 text-xs bg-red-100 text-red-800 rounded">Admin</span>
                            @elseif($user->role === 'pustakawan')
                                <span class="px-2 py-1 text-xs bg-blue-100 text-blue-800 rounded">Pustakawan</span>
                            @else
                                <span class="px-2 py-1 text-xs bg-green-100 text-green-800 rounded">Siswa</span>
                            @endif
                        </td>
                        <td class="px-4 py-3 text-center">
                            <button wire:click="edit('{{ $user->id }}')" class="text-blue-600 hover:text-blue-800 text-sm">Edit</button>
                        </td>
                    </tr>
                @empty
                    <tr><td colspan="5" class="px-4 py-8 text-center text-gray-500">Tidak ada data pengguna.</td></tr>
                @endforelse
            </tbody>
        </table>
        <div class="p-4">{{ $users->links() }}</div>
    </div>
</div>
