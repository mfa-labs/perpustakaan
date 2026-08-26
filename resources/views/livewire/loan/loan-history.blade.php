<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Riwayat Peminjaman Saya</h1>
    </div>

    <!-- Filter -->
    <div class="bg-white p-4 rounded-lg shadow mb-4">
        <div class="min-w-[200px] max-w-xs">
            <select wire:model.live="status" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                <option value="">Semua Status</option>
                <option value="active">Dipinjam</option>
                <option value="returned">Dikembalikan</option>
            </select>
        </div>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-lg shadow overflow-hidden">
        <table class="w-full">
            <thead class="bg-gray-50">
                <tr>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Buku</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Tgl Pinjam</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Tgl Kembali</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Status</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Denda</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
                @forelse($loans as $loan)
                    <tr class="hover:bg-gray-50">
                        <td class="px-4 py-3">
                            <div class="font-medium text-gray-900">{{ $loan->book->title }}</div>
                            <div class="text-sm text-gray-500">{{ $loan->book->author }}</div>
                        </td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $loan->loan_date->format('d M Y') }}</td>
                        <td class="px-4 py-3 text-sm text-gray-700">
                            {{ $loan->return_date ? $loan->return_date->format('d M Y') : $loan->due_date->format('d M Y') }}
                        </td>
                        <td class="px-4 py-3 text-center">
                            @if($loan->status === 'active')
                                @if($loan->isOverdue())
                                    <span class="px-2 py-1 text-xs bg-red-100 text-red-800 rounded">Terlambat</span>
                                @else
                                    <span class="px-2 py-1 text-xs bg-yellow-100 text-yellow-800 rounded">Dipinjam</span>
                                @endif
                            @else
                                <span class="px-2 py-1 text-xs bg-green-100 text-green-800 rounded">Dikembalikan</span>
                            @endif
                        </td>
                        <td class="px-4 py-3 text-sm">
                            @if($loan->fine)
                                <span class="text-red-600 font-bold">Rp {{ number_format($loan->fine->amount, 0, ',', '.') }}</span>
                                @if($loan->fine->paid)
                                    <span class="text-xs text-green-600 ml-1">(Lunas)</span>
                                @else
                                    <span class="text-xs text-orange-600 ml-1">(Belum Bayar)</span>
                                @endif
                            @else
                                <span class="text-gray-400">-</span>
                            @endif
                        </td>
                    </tr>
                @empty
                    <tr>
                        <td colspan="5" class="px-4 py-8 text-center text-gray-500">Belum ada riwayat peminjaman.</td>
                    </tr>
                @endforelse
            </tbody>
        </table>
        <div class="p-4">{{ $loans->links() }}</div>
    </div>
</div>
