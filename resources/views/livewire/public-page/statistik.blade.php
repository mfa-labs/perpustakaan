<div>
    <div class="max-w-7xl mx-auto px-4 py-8">
        <h1 class="text-3xl font-bold text-gray-900 mb-2">Statistik Perpustakaan</h1>
        <p class="text-gray-600 mb-8">Data kunjungan dan aktivitas perpustakaan</p>

        <!-- Summary Cards -->
        <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
            <div class="bg-white p-6 rounded-lg shadow text-center">
                <div class="text-3xl font-bold text-blue-600">{{ number_format($totalBooks) }}</div>
                <div class="text-sm text-gray-500 mt-1">Total Buku</div>
            </div>
            <div class="bg-white p-6 rounded-lg shadow text-center">
                <div class="text-3xl font-bold text-green-600">{{ number_format($totalMembers) }}</div>
                <div class="text-sm text-gray-500 mt-1">Anggota Siswa</div>
            </div>
            <div class="bg-white p-6 rounded-lg shadow text-center">
                <div class="text-3xl font-bold text-purple-600">{{ number_format($totalLoans) }}</div>
                <div class="text-sm text-gray-500 mt-1">Total Peminjaman</div>
            </div>
            <div class="bg-white p-6 rounded-lg shadow text-center">
                <div class="text-3xl font-bold text-orange-600">{{ number_format($activeLoans) }}</div>
                <div class="text-sm text-gray-500 mt-1">Sedang Dipinjam</div>
            </div>
        </div>

        <!-- Kunjungan Hari Ini -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-8">
            <div class="bg-white p-6 rounded-lg shadow">
                <h3 class="text-lg font-semibold text-gray-900 mb-4">Kunjungan Hari Ini</h3>
                <div class="flex items-center gap-8">
                    <div class="text-center">
                        <div class="text-4xl font-bold text-blue-600">{{ $todayWebVisits }}</div>
                        <div class="text-sm text-gray-500 mt-1">Kunjungan Web</div>
                    </div>
                    <div class="text-center">
                        <div class="text-4xl font-bold text-green-600">{{ $todayLibraryVisits }}</div>
                        <div class="text-sm text-gray-500 mt-1">Kunjungan Perpustakaan</div>
                    </div>
                </div>
            </div>
            <div class="bg-white p-6 rounded-lg shadow">
                <h3 class="text-lg font-semibold text-gray-900 mb-4">Total Kunjungan</h3>
                <div class="flex items-center gap-8">
                    <div class="text-center">
                        <div class="text-4xl font-bold text-blue-600">{{ number_format($totalWebVisits) }}</div>
                        <div class="text-sm text-gray-500 mt-1">Kunjungan Web</div>
                    </div>
                    <div class="text-center">
                        <div class="text-4xl font-bold text-green-600">{{ number_format($totalLibraryVisits) }}</div>
                        <div class="text-sm text-gray-500 mt-1">Kunjungan Perpustakaan</div>
                    </div>
                </div>
            </div>
        </div>

        <!-- Charts (7 Hari Terakhir) -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-8">
            <!-- Kunjungan Web -->
            <div class="bg-white p-6 rounded-lg shadow">
                <h3 class="text-lg font-semibold text-gray-900 mb-4">Kunjungan Web (7 Hari)</h3>
                @if($webVisits7Days->isEmpty())
                    <p class="text-gray-400 text-center py-8">Belum ada data</p>
                @else
                    <div class="space-y-2">
                        @foreach($webVisits7Days as $visit)
                            <div class="flex items-center gap-3">
                                <span class="text-sm text-gray-600 w-20">{{ \Carbon\Carbon::parse($visit->date)->format('d M') }}</span>
                                <div class="flex-1 bg-gray-100 rounded-full h-4">
                                    <div class="bg-blue-500 h-4 rounded-full" style="width: {{ $visit->total > 0 ? max(5, ($visit->total / max($webVisits7Days->max('total'), 1)) * 100) : 0 }}%"></div>
                                </div>
                                <span class="text-sm font-medium text-gray-700 w-8 text-right">{{ $visit->total }}</span>
                            </div>
                        @endforeach
                    </div>
                @endif
            </div>

            <!-- Kunjungan Perpustakaan -->
            <div class="bg-white p-6 rounded-lg shadow">
                <h3 class="text-lg font-semibold text-gray-900 mb-4">Kunjungan Perpustakaan (7 Hari)</h3>
                @if($libraryVisits7Days->isEmpty())
                    <p class="text-gray-400 text-center py-8">Belum ada data</p>
                @else
                    <div class="space-y-2">
                        @foreach($libraryVisits7Days as $visit)
                            <div class="flex items-center gap-3">
                                <span class="text-sm text-gray-600 w-20">{{ \Carbon\Carbon::parse($visit->date)->format('d M') }}</span>
                                <div class="flex-1 bg-gray-100 rounded-full h-4">
                                    <div class="bg-green-500 h-4 rounded-full" style="width: {{ $visit->total > 0 ? max(5, ($visit->total / max($libraryVisits7Days->max('total'), 1)) * 100) : 0 }}%"></div>
                                </div>
                                <span class="text-sm font-medium text-gray-700 w-8 text-right">{{ $visit->total }}</span>
                            </div>
                        @endforeach
                    </div>
                @endif
            </div>
        </div>

        <!-- Peminjaman 7 Hari -->
        <div class="bg-white p-6 rounded-lg shadow mb-8">
            <h3 class="text-lg font-semibold text-gray-900 mb-4">Peminjaman (7 Hari Terakhir)</h3>
            @if($loans7Days->isEmpty())
                <p class="text-gray-400 text-center py-8">Belum ada data peminjaman</p>
            @else
                <div class="grid grid-cols-7 gap-2">
                    @foreach($loans7Days as $loan)
                        <div class="text-center">
                            <div class="text-2xl font-bold text-purple-600">{{ $loan->total }}</div>
                            <div class="text-xs text-gray-500">{{ \Carbon\Carbon::parse($loan->date)->format('d M') }}</div>
                        </div>
                    @endforeach
                </div>
            @endif
        </div>

        <!-- Kategori Populer -->
        <div class="bg-white p-6 rounded-lg shadow mb-8">
            <h3 class="text-lg font-semibold text-gray-900 mb-4">Kategori Populer</h3>
            @if($popularCategories->isEmpty())
                <p class="text-gray-400 text-center py-4">Belum ada data</p>
            @else
                <div class="space-y-3">
                    @foreach($popularCategories as $cat)
                        <div class="flex items-center gap-3">
                            <span class="text-sm text-gray-700 w-40">{{ $cat->category->name ?? '-' }}</span>
                            <div class="flex-1 bg-gray-100 rounded-full h-4">
                                <div class="bg-indigo-500 h-4 rounded-full" style="width: {{ ($cat->total / max($popularCategories->max('total'), 1)) * 100 }}%"></div>
                            </div>
                            <span class="text-sm font-medium text-gray-700 w-8 text-right">{{ $cat->total }}</span>
                        </div>
                    @endforeach
                </div>
            @endif
        </div>

        <!-- Buku Terbaru -->
        <div class="bg-white p-6 rounded-lg shadow">
            <h3 class="text-lg font-semibold text-gray-900 mb-4">Buku Terbaru</h3>
            @if($latestBooks->isEmpty())
                <p class="text-gray-400 text-center py-4">Belum ada buku</p>
            @else
                <div class="overflow-x-auto">
                    <table class="w-full text-sm">
                        <thead>
                            <tr class="text-left text-gray-500 border-b">
                                <th class="pb-2 font-medium">Judul</th>
                                <th class="pb-2 font-medium">Pengarang</th>
                                <th class="pb-2 font-medium">Kategori</th>
                                <th class="pb-2 font-medium">Stok</th>
                            </tr>
                        </thead>
                        <tbody>
                            @foreach($latestBooks as $book)
                                <tr class="border-b last:border-0">
                                    <td class="py-2">{{ $book->title }}</td>
                                    <td class="py-2 text-gray-600">{{ $book->author }}</td>
                                    <td class="py-2 text-gray-600">{{ $book->category->name ?? '-' }}</td>
                                    <td class="py-2">
                                        <span class="px-2 py-1 rounded text-xs {{ $book->stock > 0 ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800' }}">
                                            {{ $book->stock }}
                                        </span>
                                    </td>
                                </tr>
                            @endforeach
                        </tbody>
                    </table>
                </div>
            @endif
        </div>
    </div>
</div>
