<div>
    <div class="flex justify-between items-center mb-6">
        <h1 class="text-2xl font-bold">Denda</h1>
        <a href="{{ route(auth()->user()->isAdmin() ? 'admin.fines.pay' : 'pustakawan.fines.pay') }}"
            class="bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded">
            Proses Pembayaran
        </a>
    </div>

    @if(session('success'))
        <div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-4">{{ session('success') }}</div>
    @endif

    <!-- Total Unpaid -->
    <div class="bg-red-50 border border-red-200 p-4 rounded-lg mb-4">
        <div class="text-sm text-red-600">Total Denda Belum Lunas</div>
        <div class="text-2xl font-bold text-red-700">Rp {{ number_format($totalUnpaid, 0, ',', '.') }}</div>
    </div>

    <!-- Filter -->
    <div class="bg-white p-4 rounded-lg shadow mb-4">
        <div class="flex flex-wrap gap-4">
            <div class="flex-1 min-w-[200px]">
                <input type="text" wire:model.live="search" placeholder="Cari nama siswa atau judul buku..."
                    class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-blue-500">
            </div>
            <div class="min-w-[150px]">
                <select wire:model.live="paidFilter" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                    <option value="">Semua Status</option>
                    <option value="unpaid">Belum Bayar</option>
                    <option value="paid">Lunas</option>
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
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Jumlah</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Status</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Tanggal Bayar</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
                @forelse($fines as $fine)
                    <tr class="hover:bg-gray-50">
                        <td class="px-4 py-3 text-sm font-mono">#{{ $fine->id }}</td>
                        <td class="px-4 py-3">
                            <div class="text-sm font-medium text-gray-900">{{ $fine->user->name }}</div>
                            <div class="text-xs text-gray-500">NISN: {{ $fine->user->nisn }}</div>
                        </td>
                        <td class="px-4 py-3 text-sm text-gray-900">{{ $fine->loan->book->title }}</td>
                        <td class="px-4 py-3 text-sm font-bold text-red-600">Rp {{ number_format($fine->amount, 0, ',', '.') }}</td>
                        <td class="px-4 py-3 text-center">
                            @if($fine->paid)
                                <span class="px-2 py-1 text-xs bg-green-100 text-green-800 rounded">Lunas</span>
                            @else
                                <span class="px-2 py-1 text-xs bg-red-100 text-red-800 rounded">Belum Bayar</span>
                            @endif
                        </td>
                        <td class="px-4 py-3 text-sm text-gray-700">
                            {{ $fine->paid_at ? $fine->paid_at->format('d M Y H:i') : '-' }}
                        </td>
                    </tr>
                @empty
                    <tr>
                        <td colspan="6" class="px-4 py-8 text-center text-gray-500">Tidak ada data denda.</td>
                    </tr>
                @endforelse
            </tbody>
        </table>
        <div class="p-4">{{ $fines->links() }}</div>
    </div>
</div>
