<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Laporan Pengembalian</h1>
    </div>

    <!-- Stats -->
    <div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-6">
        <div class="bg-green-50 p-4 rounded-lg">
            <div class="text-sm text-green-600">Total Dikembalikan</div>
            <div class="text-2xl font-bold text-green-700">{{ $stats['total'] }}</div>
        </div>
        <div class="bg-blue-50 p-4 rounded-lg">
            <div class="text-sm text-blue-600">Bulan Ini</div>
            <div class="text-2xl font-bold text-blue-700">{{ $stats['thisMonth'] }}</div>
        </div>
    </div>

    <!-- Filter -->
    <div class="bg-white p-4 rounded-lg shadow mb-4">
        <div class="flex flex-wrap gap-4">
            <div class="flex-1 min-w-[200px]">
                <input type="text" wire:model.live="search" placeholder="Cari nama siswa atau judul buku..."
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>
            <div class="min-w-[150px]">
                <input type="date" wire:model.live="dateFrom" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>
            <div class="min-w-[150px]">
                <input type="date" wire:model.live="dateTo" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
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
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Denda</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
                @forelse($loans as $loan)
                    <tr class="hover:bg-gray-50">
                        <td class="px-4 py-3 text-sm font-mono">#{{ $loan->id }}</td>
                        <td class="px-4 py-3">
                            <div class="text-sm font-medium">{{ $loan->user->name }}</div>
                        </td>
                        <td class="px-4 py-3 text-sm">{{ $loan->book->title }}</td>
                        <td class="px-4 py-3 text-sm">{{ $loan->loan_date->format('d M Y') }}</td>
                        <td class="px-4 py-3 text-sm">{{ $loan->return_date->format('d M Y') }}</td>
                        <td class="px-4 py-3 text-sm">
                            @if($loan->fine)
                                <span class="text-red-600 font-bold">Rp {{ number_format($loan->fine->amount, 0, ',', '.') }}</span>
                            @else
                                <span class="text-gray-400">-</span>
                            @endif
                        </td>
                    </tr>
                @empty
                    <tr><td colspan="6" class="px-4 py-8 text-center text-gray-500">Tidak ada data.</td></tr>
                @endforelse
            </tbody>
        </table>
        <div class="p-4">{{ $loans->links() }}</div>
    </div>
</div>
