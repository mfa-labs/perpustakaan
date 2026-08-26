<div>
    <div class="flex justify-between items-center mb-6">
        <h1 class="text-2xl font-bold">Peminjaman</h1>
        <a href="{{ route(auth()->user()->isAdmin() ? 'admin.loans.create' : 'pustakawan.loans.create') }}"
            class="bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded">
            + Proses Peminjaman
        </a>
    </div>

    @if(session('success'))
        <div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-4">{{ session('success') }}</div>
    @endif
    @if(session('error'))
        <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">{{ session('error') }}</div>
    @endif

    <!-- Filter -->
    <div class="bg-white p-4 rounded-lg shadow mb-4">
        <div class="flex flex-wrap gap-4">
            <div class="flex-1 min-w-[200px]">
                <input type="text" wire:model.live="search" placeholder="Cari nama siswa atau judul buku..."
                    class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-blue-500">
            </div>
            <div class="min-w-[150px]">
                <select wire:model.live="status" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                    <option value="">Semua Status</option>
                    <option value="active">Dipinjam</option>
                    <option value="returned">Dikembalikan</option>
                    <option value="overdue">Terlambat</option>
                </select>
            </div>
        </div>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-lg shadow overflow-hidden">
        <table class="w-full">
            <thead class="bg-gray-50">
                <tr>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">ID</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Siswa</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Buku</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Tgl Pinjam</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Tgl Kembali</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Status</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Aksi</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
                @forelse($loans as $loan)
                    <tr class="hover:bg-gray-50">
                        <td class="px-4 py-3 text-sm font-mono">#{{ $loan->id }}</td>
                        <td class="px-4 py-3">
                            <div class="text-sm font-medium text-gray-900">{{ $loan->user->name }}</div>
                            <div class="text-xs text-gray-500">NISN: {{ $loan->user->nisn }}</div>
                        </td>
                        <td class="px-4 py-3 text-sm text-gray-900">{{ $loan->book->title }}</td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $loan->loan_date->format('d M Y') }}</td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $loan->due_date->format('d M Y') }}</td>
                        <td class="px-4 py-3 text-center">
                            @if($loan->status === 'active')
                                @if($loan->isOverdue())
                                    <span class="px-2 py-1 text-xs bg-red-100 text-red-800 rounded">Terlambat</span>
                                @else
                                    <span class="px-2 py-1 text-xs bg-yellow-100 text-yellow-800 rounded">Dipinjam</span>
                                @endif
                            @elseif($loan->status === 'returned')
                                <span class="px-2 py-1 text-xs bg-green-100 text-green-800 rounded">Dikembalikan</span>
                            @else
                                <span class="px-2 py-1 text-xs bg-red-100 text-red-800 rounded">{{ $loan->status }}</span>
                            @endif
                        </td>
                        <td class="px-4 py-3 text-center">
                            @if($loan->status === 'active')
                                <button wire:click="confirmExtend('{{ $loan->id }}')"
                                    class="text-blue-600 hover:text-blue-800 text-sm">Perpanjang</button>
                            @endif
                        </td>
                    </tr>
                @empty
                    <tr>
                        <td colspan="7" class="px-4 py-8 text-center text-gray-500">Tidak ada data peminjaman.</td>
                    </tr>
                @endforelse
            </tbody>
        </table>
        <div class="p-4">{{ $loans->links() }}</div>
    </div>

    <!-- Extend Modal -->
    @if($showExtendModal)
        <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
            <div class="bg-white p-6 rounded-lg shadow-lg w-96">
                <h3 class="text-lg font-bold mb-4">Perpanjang Peminjaman?</h3>
                <p class="text-gray-600 mb-6">Perpanjang 7 hari dari tanggal jatuh tempo?</p>
                <div class="flex justify-end gap-2">
                    <button wire:click="$set('showExtendModal', false)" class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</button>
                    <button wire:click="extend" class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-700">Perpanjang</button>
                </div>
            </div>
        </div>
    @endif
</div>
