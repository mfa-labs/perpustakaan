@php
    $totalBooks = \App\Models\Book::sum('stock');
    $totalMembers = \App\Models\User::where('role', 'siswa')->count();
    $totalVisits = \App\Models\VisitLog::count();
    $todayVisits = \App\Models\VisitLog::whereDate('entry_time', today())->count();
    $activeLoans = \App\Models\Loan::where('status', 'active')->count();
    $featuredWorks = \App\Models\LiteraryWork::approved()->featured()->latest('published_at')->limit(3)->get();
    $latestAnnouncements = \App\Models\Announcement::published()->latest('published_at')->limit(3)->get();
    $libraryName = \App\Models\Setting::getValue('library_name', 'Perpustakaan');
    $schoolName = \App\Models\Setting::getValue('school_name', 'Sekolah');
@endphp

<x-layouts.public title="Beranda — {{ $libraryName }}">
    <!-- Hero -->
    <div class="bg-gradient-to-br from-blue-600 via-blue-700 to-blue-900 text-white">
        <div class="max-w-7xl mx-auto px-4 py-20 md:py-28 text-center">
            <h1 class="text-4xl md:text-5xl font-bold mb-4">{{ $libraryName }}</h1>
            <p class="text-xl text-blue-100 mb-8 max-w-2xl mx-auto">Mari gemar membaca, wujudkan generasi cerdas</p>
            <div class="flex justify-center gap-4 flex-wrap">
                <a href="{{ route('public.katalog') }}" class="bg-white text-blue-700 hover:bg-blue-50 font-semibold py-3 px-8 rounded-lg transition">
                    Lihat Katalog
                </a>
                <a href="{{ route('public.literary-works') }}" class="bg-purple-500 hover:bg-purple-600 text-white font-semibold py-3 px-8 rounded-lg transition">
                    Pojok Literasi
                </a>
                <a href="{{ route('public.sop') }}" class="border border-white/30 hover:bg-white/10 text-white font-semibold py-3 px-8 rounded-lg transition">
                    SOP
                </a>
            </div>
        </div>
    </div>

    <!-- Stats -->
    <div class="max-w-7xl mx-auto px-4 -mt-8">
        <div class="grid grid-cols-2 md:grid-cols-5 gap-4">
            <div class="bg-white p-5 rounded-xl shadow-md text-center">
                <div class="text-3xl font-bold text-blue-600">{{ number_format($totalBooks) }}</div>
                <div class="text-sm text-slate-500 mt-1">Total Buku</div>
            </div>
            <div class="bg-white p-5 rounded-xl shadow-md text-center">
                <div class="text-3xl font-bold text-emerald-600">{{ number_format($totalMembers) }}</div>
                <div class="text-sm text-slate-500 mt-1">Anggota</div>
            </div>
            <div class="bg-white p-5 rounded-xl shadow-md text-center">
                <div class="text-3xl font-bold text-purple-600">{{ number_format($activeLoans) }}</div>
                <div class="text-sm text-slate-500 mt-1">Dipinjam</div>
            </div>
            <div class="bg-white p-5 rounded-xl shadow-md text-center">
                <div class="text-3xl font-bold text-amber-600">{{ number_format($todayVisits) }}</div>
                <div class="text-sm text-slate-500 mt-1">Kunjungan Hari Ini</div>
            </div>
            <div class="bg-white p-5 rounded-xl shadow-md text-center">
                <div class="text-3xl font-bold text-indigo-600">{{ number_format($totalVisits) }}</div>
                <div class="text-sm text-slate-500 mt-1">Total Kunjungan</div>
            </div>
        </div>
    </div>

    <!-- Features -->
    <div class="max-w-7xl mx-auto px-4 py-16">
        <h2 class="text-2xl font-bold text-slate-900 text-center mb-8">Layanan Kami</h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6">
            <a href="{{ route('public.katalog') }}" class="bg-white p-6 rounded-xl shadow-sm hover:shadow-md transition-shadow text-center group">
                <div class="w-14 h-14 bg-blue-100 rounded-xl flex items-center justify-center mx-auto mb-4 group-hover:bg-blue-200 transition">
                    <span class="text-2xl">📚</span>
                </div>
                <h3 class="font-semibold text-slate-900 mb-1">Katalog Buku</h3>
                <p class="text-sm text-slate-500">Jelajahi koleksi buku perpustakaan</p>
            </a>
            <a href="{{ route('public.literary-works') }}" class="bg-white p-6 rounded-xl shadow-sm hover:shadow-md transition-shadow text-center group">
                <div class="w-14 h-14 bg-purple-100 rounded-xl flex items-center justify-center mx-auto mb-4 group-hover:bg-purple-200 transition">
                    <span class="text-2xl">✍️</span>
                </div>
                <h3 class="font-semibold text-slate-900 mb-1">Pojok Literasi</h3>
                <p class="text-sm text-slate-500">Baca karya-karya terbaik siswa</p>
            </a>
            <a href="{{ route('public.statistik') }}" class="bg-white p-6 rounded-xl shadow-sm hover:shadow-md transition-shadow text-center group">
                <div class="w-14 h-14 bg-emerald-100 rounded-xl flex items-center justify-center mx-auto mb-4 group-hover:bg-emerald-200 transition">
                    <span class="text-2xl">📊</span>
                </div>
                <h3 class="font-semibold text-slate-900 mb-1">Statistik</h3>
                <p class="text-sm text-slate-500">Data kunjungan & aktivitas</p>
            </a>
            <a href="{{ route('public.contact') }}" class="bg-white p-6 rounded-xl shadow-sm hover:shadow-md transition-shadow text-center group">
                <div class="w-14 h-14 bg-amber-100 rounded-xl flex items-center justify-center mx-auto mb-4 group-hover:bg-amber-200 transition">
                    <span class="text-2xl">💬</span>
                </div>
                <h3 class="font-semibold text-slate-900 mb-1">Buku Tamu</h3>
                <p class="text-sm text-slate-500">Berikan saran dan kritik</p>
            </a>
        </div>
    </div>

    <!-- Pengumuman + Karya Unggulan -->
    <div class="max-w-7xl mx-auto px-4 pb-16">
        <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
            <!-- Pengumuman -->
            @if($latestAnnouncements->isNotEmpty())
                <div>
                    <div class="flex justify-between items-center mb-4">
                        <h2 class="text-xl font-bold text-slate-900">Pengumuman</h2>
                        <a href="{{ route('public.announcements') }}" class="text-sm text-blue-600 hover:underline">Lihat Semua &rarr;</a>
                    </div>
                    <div class="space-y-3">
                        @foreach($latestAnnouncements as $item)
                            <a href="{{ route('public.announcement', $item->id) }}" class="block bg-white p-4 rounded-xl shadow-sm hover:shadow-md transition-shadow">
                                <h3 class="font-semibold text-slate-900">{{ $item->title }}</h3>
                                <p class="text-xs text-slate-400 mt-1">{{ $item->published_at?->format('d M Y') }}</p>
                                <p class="text-sm text-slate-500 mt-1 line-clamp-2">{{ \Illuminate\Support\Str::limit(strip_tags($item->content), 120) }}</p>
                            </a>
                        @endforeach
                    </div>
                </div>
            @endif

            <!-- Karya Unggulan -->
            @if($featuredWorks->isNotEmpty())
                <div>
                    <div class="flex justify-between items-center mb-4">
                        <h2 class="text-xl font-bold text-slate-900">Karya Unggulan</h2>
                        <a href="{{ route('public.literary-works') }}" class="text-sm text-purple-600 hover:underline">Lihat Semua &rarr;</a>
                    </div>
                    <div class="space-y-3">
                        @foreach($featuredWorks as $work)
                            <a href="{{ route('public.literary-work', $work->id) }}" class="block bg-white p-4 rounded-xl shadow-sm hover:shadow-md transition-shadow">
                                <div class="flex items-center gap-2 mb-1">
                                    <span class="text-xs px-2 py-0.5 rounded-full bg-purple-100 text-purple-700">{{ ucfirst($work->category) }}</span>
                                </div>
                                <h3 class="font-semibold text-slate-900">{{ $work->title }}</h3>
                                <p class="text-sm text-slate-500">{{ $work->author_name }} {{ $work->author_class ? "({$work->author_class})" : '' }}</p>
                            </a>
                        @endforeach
                    </div>
                </div>
            @endif
        </div>
    </div>

    <!-- Jam Buka -->
    <div class="max-w-7xl mx-auto px-4 pb-16">
        <div class="bg-white p-6 rounded-xl shadow-sm max-w-md mx-auto text-center">
            <h3 class="font-semibold text-slate-900 mb-3">Jam Buka Perpustakaan</h3>
            <p class="text-sm text-slate-600">Senin - Jumat: {{ \App\Models\Setting::getValue('opening_hours_weekday', '07.00 - 15.00') }}</p>
            <p class="text-sm text-slate-600">Sabtu: {{ \App\Models\Setting::getValue('opening_hours_saturday', '07.00 - 12.00') }}</p>
        </div>
    </div>
</x-layouts.public>
