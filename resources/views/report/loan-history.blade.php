<x-layouts.app title="Riwayat Peminjaman">
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Riwayat Peminjaman</h1>
    </div>

    <!-- Stats -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
        <div class="bg-blue-50 p-4 rounded-lg">
            <div class="text-sm text-blue-600">Total</div>
            <div class="text-2xl font-bold text-blue-700">{{ $stats['total'] }}</div>
        </div>
        <div class="bg-yellow-50 p-4 rounded-lg">
            <div class="text-sm text-yellow-600">Aktif</div>
            <div class="text-2xl font-bold text-yellow-700">{{ $stats['active'] }}</div>
        </div>
        <div class="bg-green-50 p-4 rounded-lg">
            <div class="text-sm text-green-600">Dikembalikan</div>
            <div class="text-2xl font-bold text-green-700">{{ $stats['returned'] }}</div>
        </div>
        <div class="bg-red-50 p-4 rounded-lg">
            <div class="text-sm text-red-600">Terlambat</div>
            <div class="text-2xl font-bold text-red-700">{{ $stats['overdue'] }}</div>
        </div>
    </div>

    <!-- View Toggle -->
    <div class="flex flex-wrap gap-2 mb-4">
        @php
            $views = [
                'all' => 'Semua',
                'per-buku' => 'Per Buku',
                'per-hari' => 'Per Hari',
                'per-siswa' => 'Per Siswa',
            ];
            $baseUrl = request()->routeIs('admin.*') ? '/admin/reports/loan-history' : '/pustakawan/reports/loan-history';
        @endphp
        @foreach($views as $key => $label)
            <a href="{{ $baseUrl }}?view={{ $key }}&date_from={{ $dateFrom }}&date_to={{ $dateTo }}&search={{ $search }}"
                class="px-4 py-2 rounded-lg text-sm font-medium transition {{ $view === $key ? 'bg-blue-600 text-white' : 'bg-white text-gray-600 hover:bg-gray-100 border' }}">
                {{ $label }}
            </a>
        @endforeach
    </div>

    <!-- Filter -->
    <div class="bg-white rounded-xl shadow-sm p-4 mb-6">
        <form method="GET" class="flex flex-wrap items-end gap-4">
            <input type="hidden" name="view" value="{{ $view }}">
            <div class="flex-1 min-w-[200px]">
                <label class="block text-sm font-medium text-gray-700 mb-1">Cari</label>
                <input type="text" name="search" value="{{ $search }}" placeholder="Nama siswa, NISN, atau judul buku..."
                    class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500">
            </div>
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Dari</label>
                <input type="date" name="date_from" value="{{ $dateFrom }}" class="px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500">
            </div>
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Sampai</label>
                <input type="date" name="date_to" value="{{ $dateTo }}" class="px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500">
            </div>
            <button type="submit" class="px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg text-sm font-medium transition">
                Filter
            </button>
            <a href="{{ $baseUrl }}?view={{ $view }}&date_from={{ $dateFrom }}&date_to={{ $dateTo }}&search={{ $search }}&export=csv"
                class="px-4 py-2 bg-green-600 hover:bg-green-700 text-white rounded-lg text-sm font-medium transition">
                Export CSV
            </a>
        </form>
    </div>

    <!-- Content -->
    @if($view === 'all')
        <!-- Tabel Semua -->
        <div class="bg-white rounded-xl shadow-sm overflow-hidden">
            <div class="overflow-x-auto">
                <table class="w-full text-sm">
                    <thead class="bg-gray-50">
                        <tr>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">ID</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Siswa</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Buku</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Tgl Pinjam</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Jatuh Tempo</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Tgl Kembali</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Status</th>
                            <th class="px-4 py-3 text-right text-xs font-medium text-gray-500 uppercase">Denda</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        @forelse($data as $loan)
                            <tr class="hover:bg-gray-50">
                                <td class="px-4 py-3 text-sm font-mono">#{{ $loan->id }}</td>
                                <td class="px-4 py-3">
                                    <div class="text-sm font-medium">{{ $loan->user->name }}</div>
                                    <div class="text-xs text-gray-500">NISN: {{ $loan->user->nisn }}</div>
                                </td>
                                <td class="px-4 py-3 text-sm">{{ $loan->book->title }}</td>
                                <td class="px-4 py-3 text-sm">{{ $loan->loan_date->format('d M Y') }}</td>
                                <td class="px-4 py-3 text-sm {{ $loan->isOverdue() ? 'text-red-600 font-bold' : '' }}">
                                    {{ $loan->due_date->format('d M Y') }}
                                </td>
                                <td class="px-4 py-3 text-sm">
                                    {{ $loan->return_date ? $loan->return_date->format('d M Y') : '-' }}
                                </td>
                                <td class="px-4 py-3 text-center">
                                    @if($loan->status === 'returned')
                                        <span class="px-2 py-1 text-xs bg-green-100 text-green-800 rounded">Dikembalikan</span>
                                    @elseif($loan->isOverdue())
                                        <span class="px-2 py-1 text-xs bg-red-100 text-red-800 rounded">Terlambat {{ $loan->days_overdue }}h</span>
                                    @else
                                        <span class="px-2 py-1 text-xs bg-yellow-100 text-yellow-800 rounded">Aktif</span>
                                    @endif
                                </td>
                                <td class="px-4 py-3 text-sm text-right">
                                    @if($loan->fine)
                                        Rp {{ number_format($loan->fine->amount, 0, ',', '.') }}
                                    @else
                                        -
                                    @endif
                                </td>
                            </tr>
                        @empty
                            <tr><td colspan="8" class="px-4 py-8 text-center text-gray-400">Tidak ada data</td></tr>
                        @endforelse
                    </tbody>
                </table>
            </div>
            @if($data instanceof \Illuminate\Pagination\LengthAwarePaginator)
                <div class="p-4">{{ $data->links() }}</div>
            @endif
        </div>

    @elseif($view === 'per-buku')
        <!-- Tabel Per Buku -->
        <div class="bg-white rounded-xl shadow-sm overflow-hidden">
            <div class="overflow-x-auto">
                <table class="w-full text-sm">
                    <thead class="bg-gray-50">
                        <tr>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Buku</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Kategori</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Total Pinjam</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Masih Aktif</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Dikembalikan</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Terlambat</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        @forelse($data as $row)
                            <tr class="hover:bg-gray-50">
                                <td class="px-4 py-3 text-sm font-medium">{{ $row['book']->title }}</td>
                                <td class="px-4 py-3 text-sm text-gray-500">{{ $row['book']->category->name ?? '-' }}</td>
                                <td class="px-4 py-3 text-center">
                                    <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-blue-100 text-blue-700 text-sm font-medium">{{ $row['total'] }}</span>
                                </td>
                                <td class="px-4 py-3 text-center">
                                    <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-yellow-100 text-yellow-700 text-sm font-medium">{{ $row['active'] }}</span>
                                </td>
                                <td class="px-4 py-3 text-center">
                                    <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-green-100 text-green-700 text-sm font-medium">{{ $row['returned'] }}</span>
                                </td>
                                <td class="px-4 py-3 text-center">
                                    <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-red-100 text-red-700 text-sm font-medium">{{ $row['overdue'] }}</span>
                                </td>
                            </tr>
                        @empty
                            <tr><td colspan="6" class="px-4 py-8 text-center text-gray-400">Tidak ada data</td></tr>
                        @endforelse
                    </tbody>
                </table>
            </div>
        </div>

    @elseif($view === 'per-hari')
        <!-- Tabel Per Hari -->
        <div class="bg-white rounded-xl shadow-sm overflow-hidden">
            <div class="overflow-x-auto">
                <table class="w-full text-sm">
                    <thead class="bg-gray-50">
                        <tr>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Tanggal</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Jumlah Pinjam</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Dikembalikan</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Terlambat</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        @forelse($data as $row)
                            <tr class="hover:bg-gray-50">
                                <td class="px-4 py-3 text-sm font-medium">{{ \Carbon\Carbon::parse($row['date'])->format('d M Y') }}</td>
                                <td class="px-4 py-3 text-center">
                                    <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-blue-100 text-blue-700 text-sm font-medium">{{ $row['total'] }}</span>
                                </td>
                                <td class="px-4 py-3 text-center">
                                    <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-green-100 text-green-700 text-sm font-medium">{{ $row['returned'] }}</span>
                                </td>
                                <td class="px-4 py-3 text-center">
                                    <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-red-100 text-red-700 text-sm font-medium">{{ $row['overdue'] }}</span>
                                </td>
                            </tr>
                        @empty
                            <tr><td colspan="4" class="px-4 py-8 text-center text-gray-400">Tidak ada data</td></tr>
                        @endforelse
                    </tbody>
                </table>
            </div>
        </div>

    @elseif($view === 'per-siswa')
        <!-- Tabel Per Siswa -->
        <div class="bg-white rounded-xl shadow-sm overflow-hidden">
            <div class="overflow-x-auto">
                <table class="w-full text-sm">
                    <thead class="bg-gray-50">
                        <tr>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Siswa</th>
                            <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">NISN</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Total Pinjam</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Masih Aktif</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Dikembalikan</th>
                            <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Terlambat</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        @forelse($data as $row)
                            <tr class="hover:bg-gray-50">
                                <td class="px-4 py-3 text-sm font-medium">{{ $row['user']->name }}</td>
                                <td class="px-4 py-3 text-sm text-gray-500">{{ $row['user']->nisn }}</td>
                                <td class="px-4 py-3 text-center">
                                    <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-blue-100 text-blue-700 text-sm font-medium">{{ $row['total'] }}</span>
                                </td>
                                <td class="px-4 py-3 text-center">
                                    <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-yellow-100 text-yellow-700 text-sm font-medium">{{ $row['active'] }}</span>
                                </td>
                                <td class="px-4 py-3 text-center">
                                    <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-green-100 text-green-700 text-sm font-medium">{{ $row['returned'] }}</span>
                                </td>
                                <td class="px-4 py-3 text-center">
                                    <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-red-100 text-red-700 text-sm font-medium">{{ $row['overdue'] }}</span>
                                </td>
                            </tr>
                        @empty
                            <tr><td colspan="6" class="px-4 py-8 text-center text-gray-400">Tidak ada data</td></tr>
                        @endforelse
                    </tbody>
                </table>
            </div>
        </div>
    @endif
</x-layouts.app>
