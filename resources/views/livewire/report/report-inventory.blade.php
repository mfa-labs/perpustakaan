<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Laporan Inventaris</h1>
    </div>

    <!-- Stats -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
        <div class="bg-blue-50 p-4 rounded-lg">
            <div class="text-sm text-blue-600">Total Judul</div>
            <div class="text-2xl font-bold text-blue-700">{{ $stats['total'] }}</div>
        </div>
        <div class="bg-purple-50 p-4 rounded-lg">
            <div class="text-sm text-purple-600">Total Eksmplar</div>
            <div class="text-2xl font-bold text-purple-700">{{ $stats['totalCopies'] }}</div>
        </div>
        <div class="bg-green-50 p-4 rounded-lg">
            <div class="text-sm text-green-600">Tersedia</div>
            <div class="text-2xl font-bold text-green-700">{{ $stats['available'] }}</div>
        </div>
        <div class="bg-red-50 p-4 rounded-lg">
            <div class="text-sm text-red-600">Stok Habis</div>
            <div class="text-2xl font-bold text-red-700">{{ $stats['empty'] }}</div>
        </div>
    </div>

    <!-- Filter -->
    <div class="bg-white p-4 rounded-lg shadow mb-4">
        <div class="flex flex-wrap gap-4">
            <div class="flex-1 min-w-[200px]">
                <input type="text" wire:model.live="search" placeholder="Cari judul, pengarang, ISBN..."
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>
            <div class="min-w-[150px]">
                <select wire:model.live="stockFilter" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                    <option value="">Semua Stok</option>
                    <option value="available">Tersedia</option>
                    <option value="empty">Stok Habis</option>
                </select>
            </div>
        </div>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-lg shadow overflow-hidden">
        <table class="w-full">
            <thead class="bg-gray-50">
                <tr>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Judul</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Pengarang</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Kategori</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">ISBN</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Stok</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Status</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
                @forelse($books as $book)
                    <tr class="hover:bg-gray-50">
                        <td class="px-4 py-3">
                            <div class="font-medium text-gray-900">{{ $book->title }}</div>
                            <div class="text-xs text-gray-500">{{ $book->publisher }}, {{ $book->year }}</div>
                        </td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $book->author }}</td>
                        <td class="px-4 py-3">
                            <span class="px-2 py-1 text-xs bg-blue-100 text-blue-800 rounded">{{ $book->category->name }}</span>
                        </td>
                        <td class="px-4 py-3 text-sm font-mono text-gray-700">{{ $book->isbn }}</td>
                        <td class="px-4 py-3 text-center font-bold">{{ $book->stock }}</td>
                        <td class="px-4 py-3 text-center">
                            <span class="px-2 py-1 text-xs rounded {{ $book->stock > 0 ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800' }}">
                                {{ $book->stock > 0 ? 'Tersedia' : 'Habis' }}
                            </span>
                        </td>
                    </tr>
                @empty
                    <tr><td colspan="6" class="px-4 py-8 text-center text-gray-500">Tidak ada data.</td></tr>
                @endforelse
            </tbody>
        </table>
        <div class="p-4">{{ $books->links() }}</div>
    </div>
</div>
