<div>
    <div class="max-w-5xl mx-auto px-4 py-8">
        <!-- Header -->
        <div class="text-center mb-10">
            <div class="inline-flex items-center justify-center w-16 h-16 bg-blue-100 rounded-2xl mb-4">
                <span class="text-3xl">📋</span>
            </div>
            <h1 class="text-3xl font-bold text-slate-900 mb-2">SOP Perpustakaan</h1>
            <p class="text-slate-500 max-w-xl mx-auto">Standar Operasional Prosedur yang berlaku di perpustakaan. Pastikan kamu memahami aturan sebelum meminjam buku.</p>
        </div>

        @if(count($sections) > 0)
            <!-- Quick Info -->
            <div class="grid grid-cols-2 md:grid-cols-4 gap-3 mb-10">
                <div class="bg-white rounded-xl p-4 text-center shadow-sm">
                    <div class="text-2xl mb-1">📖</div>
                    <div class="text-xs font-medium text-slate-500">Max Pinjam</div>
                    <div class="text-lg font-bold text-slate-900">3 Buku</div>
                </div>
                <div class="bg-white rounded-xl p-4 text-center shadow-sm">
                    <div class="text-2xl mb-1">📅</div>
                    <div class="text-xs font-medium text-slate-500">Masa Pinjam</div>
                    <div class="text-lg font-bold text-slate-900">7 Hari</div>
                </div>
                <div class="bg-white rounded-xl p-4 text-center shadow-sm">
                    <div class="text-2xl mb-1">🔄</div>
                    <div class="text-xs font-medium text-slate-500">Perpanjangan</div>
                    <div class="text-lg font-bold text-slate-900">1 Kali</div>
                </div>
                <div class="bg-white rounded-xl p-4 text-center shadow-sm">
                    <div class="text-2xl mb-1">💰</div>
                    <div class="text-xs font-medium text-slate-500">Denda/Hari</div>
                    <div class="text-lg font-bold text-slate-900">Rp 500</div>
                </div>
            </div>

            <!-- Table of Contents -->
            <div class="bg-slate-50 rounded-xl p-4 mb-8">
                <h3 class="text-sm font-semibold text-slate-700 mb-3">Daftar Isi</h3>
                <div class="flex flex-wrap gap-2">
                    @foreach($sections as $index => $section)
                        <a href="#sop-{{ $index }}" class="inline-flex items-center gap-1.5 px-3 py-1.5 bg-white rounded-lg text-sm text-slate-600 hover:text-blue-600 hover:bg-blue-50 transition shadow-sm">
                            <span>{{ $section['icon'] }}</span>
                            <span>{{ $section['title'] }}</span>
                        </a>
                    @endforeach
                </div>
            </div>

            <!-- Sections -->
            <div class="space-y-4" x-data="{ open: null }">
                @foreach($sections as $index => $section)
                    <div id="sop-{{ $index }}" class="bg-white rounded-xl shadow-sm overflow-hidden scroll-mt-20">
                        <button @click="open = open === {{ $index }} ? null : {{ $index }}"
                            class="w-full flex items-center gap-4 px-6 py-5 text-left hover:bg-slate-50 transition">
                            <span class="text-2xl flex-shrink-0">{{ $section['icon'] }}</span>
                            <div class="flex-1">
                                <h2 class="font-semibold text-slate-900">{{ $section['title'] }}</h2>
                                <p class="text-xs text-slate-400 mt-0.5">{{ count($section['items']) }} aturan</p>
                            </div>
                            <svg class="w-5 h-5 text-slate-400 flex-shrink-0 transition-transform duration-200"
                                :class="open === {{ $index }} ? 'rotate-180' : ''"
                                fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/>
                            </svg>
                        </button>
                        <div x-show="open === {{ $index }}" x-collapse x-cloak class="border-t border-slate-100">
                            <div class="px-6 py-4 space-y-2">
                                @foreach($section['items'] as $item)
                                    @php
                                        $clean = ltrim($item, '0123456789. ');
                                        $isBold = str_contains($item, '**');
                                    @endphp
                                    <div class="flex items-start gap-3">
                                        <span class="w-6 h-6 rounded-full bg-blue-50 text-blue-600 text-xs font-medium flex items-center justify-center flex-shrink-0 mt-0.5">
                                            {{ $loop->iteration }}
                                        </span>
                                        <p class="text-sm text-slate-600 leading-relaxed">
                                            {!! Str::markdown($clean) !!}
                                        </p>
                                    </div>
                                @endforeach
                            </div>
                        </div>
                    </div>
                @endforeach
            </div>

            <!-- Footer Note -->
            <div class="mt-8 bg-amber-50 border border-amber-200 rounded-xl p-5">
                <div class="flex items-start gap-3">
                    <span class="text-xl">⚠️</span>
                    <div>
                        <h4 class="font-semibold text-amber-800 text-sm">Perhatian</h4>
                        <p class="text-sm text-amber-700 mt-1">Pelanggaran terhadap tata tertib perpustakaan dapat mengakibatkan pembekuan kartu anggota sementara.</p>
                    </div>
                </div>
            </div>
        @else
            <div class="bg-white rounded-xl shadow-sm p-12 text-center text-slate-500">
                Konten SOP belum tersedia.
            </div>
        @endif
    </div>
</div>
