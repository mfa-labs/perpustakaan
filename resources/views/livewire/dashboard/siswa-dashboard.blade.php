<div>
    <!-- Welcome -->
    <div class="bg-gradient-to-r from-blue-600 to-blue-800 rounded-2xl p-6 mb-6 text-white">
        <h1 class="text-2xl font-bold">Halo, {{ auth()->user()->name }}! 👋</h1>
        <p class="text-blue-100 mt-1">Selamat datang di perpustakaan. Kelola peminjamanmu di sini.</p>
    </div>

    <!-- Stats Cards -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-6">
        <div class="bg-white rounded-xl p-4 shadow-sm text-center">
            <div class="text-2xl font-bold text-blue-600">{{ $borrowedCount }}</div>
            <div class="text-xs text-gray-500 mt-1">Dipinjam</div>
            <div class="text-xs text-gray-400">/ {{ $maxBorrow }} maks</div>
        </div>
        <div class="bg-white rounded-xl p-4 shadow-sm text-center">
            <div class="text-2xl font-{{ $overdueLoans->count() > 0 ? 'red' : 'green' }}-600">{{ $overdueLoans->count() }}</div>
            <div class="text-xs text-gray-500 mt-1">Terlambat</div>
        </div>
        <div class="bg-white rounded-xl p-4 shadow-sm text-center">
            <div class="text-2xl font-{{ $dueSoonLoans->count() > 0 ? 'amber' : 'green' }}-600">{{ $dueSoonLoans->count() }}</div>
            <div class="text-xs text-gray-500 mt-1">Sekali Jatuh Tempo</div>
        </div>
        <div class="bg-white rounded-xl p-4 shadow-sm text-center">
            <div class="text-2xl font-{{ $totalFines > 0 ? 'red' : 'green' }}-600">Rp {{ number_format($totalFines, 0, ',', '.') }}</div>
            <div class="text-xs text-gray-500 mt-1">Denda Belum Bayar</div>
        </div>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- Active Loans -->
        <div class="bg-white rounded-xl shadow-sm p-6">
            <h2 class="font-bold text-gray-900 mb-4">Buku Dipinjam</h2>
            @if($activeLoans->count() > 0)
                <div class="space-y-3">
                    @foreach($activeLoans as $loan)
                        @php
                            $daysLeft = \Carbon\Carbon::parse($loan->due_date)->diffInDays(now());
                            $isOverdue = \Carbon\Carbon::parse($loan->due_date)->isPast();
                            $isDueSoon = !$isOverdue && $daysLeft <= 3;
                        @endphp
                        <div class="flex items-center justify-between p-3 rounded-lg border {{ $isOverdue ? 'border-red-200 bg-red-50' : ($isDueSoon ? 'border-amber-200 bg-amber-50' : 'border-gray-100') }}">
                            <div>
                                <div class="font-medium text-sm text-gray-900">{{ $loan->book->title }}</div>
                                <div class="text-xs text-gray-500">Kembali: {{ \Carbon\Carbon::parse($loan->due_date)->format('d M Y') }}</div>
                            </div>
                            <span class="text-xs px-2 py-1 rounded-full font-medium {{ $isOverdue ? 'bg-red-100 text-red-700' : ($isDueSoon ? 'bg-amber-100 text-amber-700' : 'bg-blue-100 text-blue-700') }}">
                                {{ $isOverdue ? 'Terlambat ' . $daysLeft . ' hari' : ($isDueSoon ? $daysLeft . ' hari lagi' : $daysLeft . ' hari lagi') }}
                            </span>
                        </div>
                    @endforeach
                </div>
            @else
                <div class="text-center py-8 text-gray-400">
                    <div class="text-3xl mb-2">📚</div>
                    <p class="text-sm">Belum ada buku dipinjam</p>
                </div>
            @endif
            <a href="{{ route('siswa.loans.index') }}" class="block text-center text-sm text-blue-600 hover:text-blue-800 mt-4 font-medium">Lihat Riwayat →</a>
        </div>

        <!-- Quick Links -->
        <div class="bg-white rounded-xl shadow-sm p-6">
            <h2 class="font-bold text-gray-900 mb-4">Akses Cepat</h2>
            <div class="grid grid-cols-2 gap-3">
                <a href="{{ route('public.katalog') }}" class="flex items-center gap-3 p-3 rounded-lg border border-gray-100 hover:border-blue-200 hover:bg-blue-50 transition">
                    <span class="text-2xl">📖</span>
                    <div>
                        <div class="text-sm font-medium text-gray-900">Katalog</div>
                        <div class="text-xs text-gray-500">Cari buku</div>
                    </div>
                </a>
                <a href="{{ route('public.literary-works') }}" class="flex items-center gap-3 p-3 rounded-lg border border-gray-100 hover:border-purple-200 hover:bg-purple-50 transition">
                    <span class="text-2xl">✍️</span>
                    <div>
                        <div class="text-sm font-medium text-gray-900">Pojok Literasi</div>
                        <div class="text-xs text-gray-500">Karya sastra</div>
                    </div>
                </a>
                <a href="{{ route('public.sop') }}" class="flex items-center gap-3 p-3 rounded-lg border border-gray-100 hover:border-emerald-200 hover:bg-emerald-50 transition">
                    <span class="text-2xl">📋</span>
                    <div>
                        <div class="text-sm font-medium text-gray-900">SOP</div>
                        <div class="text-xs text-gray-500">Tata tertib</div>
                    </div>
                </a>
                <a href="{{ route('public.announcements') }}" class="flex items-center gap-3 p-3 rounded-lg border border-gray-100 hover:border-amber-200 hover:bg-amber-50 transition">
                    <span class="text-2xl">📢</span>
                    <div>
                        <div class="text-sm font-medium text-gray-900">Pengumuman</div>
                        <div class="text-xs text-gray-500">Info terbaru</div>
                    </div>
                </a>
            </div>
        </div>
    </div>

    <!-- Recent History -->
    @if($loanHistory->count() > 0)
        <div class="bg-white rounded-xl shadow-sm p-6 mt-6">
            <h2 class="font-bold text-gray-900 mb-4">Riwayat Terakhir</h2>
            <div class="overflow-x-auto">
                <table class="w-full text-sm">
                    <thead>
                        <tr class="text-left text-gray-500 border-b">
                            <th class="pb-2 font-medium">Buku</th>
                            <th class="pb-2 font-medium">Tgl Pinjam</th>
                            <th class="pb-2 font-medium">Tgl Kembali</th>
                            <th class="pb-2 font-medium">Status</th>
                        </tr>
                    </thead>
                    <tbody>
                        @foreach($loanHistory as $loan)
                            <tr class="border-b border-gray-50">
                                <td class="py-2.5 text-gray-900">{{ $loan->book->title }}</td>
                                <td class="py-2.5 text-gray-500">{{ \Carbon\Carbon::parse($loan->loan_date)->format('d M Y') }}</td>
                                <td class="py-2.5 text-gray-500">{{ $loan->return_date ? \Carbon\Carbon::parse($loan->return_date)->format('d M Y') : '-' }}</td>
                                <td class="py-2.5">
                                    <span class="px-2 py-0.5 rounded-full text-xs font-medium {{ $loan->status === 'active' ? 'bg-blue-100 text-blue-700' : ($loan->status === 'returned' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700') }}">
                                        {{ $loan->status === 'active' ? 'Dipinjam' : ($loan->status === 'returned' ? 'Dikembalikan' : 'Terlambat') }}
                                    </span>
                                </td>
                            </tr>
                        @endforeach
                    </tbody>
                </table>
            </div>
        </div>
    @endif
</div>
