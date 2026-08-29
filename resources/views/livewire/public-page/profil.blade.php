<div>
    <!-- Hero -->
    <div class="bg-gradient-to-br from-emerald-600 via-emerald-700 to-emerald-900 text-white">
        <div class="max-w-5xl mx-auto px-4 py-16 text-center">
            <div class="inline-flex items-center justify-center w-20 h-20 bg-white/20 rounded-2xl mb-6">
                <span class="text-4xl">📚</span>
            </div>
            <h1 class="text-4xl font-bold mb-2">{{ $libraryName }}</h1>
            <p class="text-emerald-100 text-lg">{{ $schoolName }}</p>
        </div>
    </div>

    <div class="max-w-5xl mx-auto px-4 -mt-8 pb-16">
        @if(count($sections) > 0)
            {{-- Visi & Misi --}}
            @php
                $visi = collect($sections)->firstWhere('type', 'visi');
                $misi = collect($sections)->firstWhere('type', 'misi');
            @endphp
            @if($visi || $misi)
                <div class="grid grid-cols-1 md:grid-cols-2 gap-6 mb-8">
                    @if($visi)
                        <div class="bg-white rounded-xl shadow-sm p-6">
                            <div class="flex items-center gap-3 mb-4">
                                <span class="text-2xl">🎯</span>
                                <h2 class="text-xl font-bold text-slate-900">Visi</h2>
                            </div>
                            @foreach($visi['content'] as $line)
                                <p class="text-slate-600 leading-relaxed">{{ ltrim($line, '- ') }}</p>
                            @endforeach
                        </div>
                    @endif
                    @if($misi)
                        <div class="bg-white rounded-xl shadow-sm p-6">
                            <div class="flex items-center gap-3 mb-4">
                                <span class="text-2xl">🚀</span>
                                <h2 class="text-xl font-bold text-slate-900">Misi</h2>
                            </div>
                            <ul class="space-y-2">
                                @foreach($misi['content'] as $line)
                                    <li class="flex items-start gap-2 text-slate-600">
                                        <span class="w-5 h-5 rounded-full bg-emerald-100 text-emerald-600 text-xs flex items-center justify-center flex-shrink-0 mt-0.5">{{ $loop->iteration }}</span>
                                        <span>{{ ltrim($line, '0123456789. ') }}</span>
                                    </li>
                                @endforeach
                            </ul>
                        </div>
                    @endif
                </div>
            @endif

            {{-- Sejarah --}}
            @php $sejarah = collect($sections)->firstWhere('type', 'sejarah'); @endphp
            @if($sejarah)
                <div class="bg-white rounded-xl shadow-sm p-6 mb-8">
                    <div class="flex items-center gap-3 mb-4">
                        <span class="text-2xl">📜</span>
                        <h2 class="text-xl font-bold text-slate-900">Sejarah</h2>
                    </div>
                    @foreach($sejarah['content'] as $line)
                        <p class="text-slate-600 leading-relaxed mb-2">{{ $line }}</p>
                    @endforeach
                </div>
            @endif

            {{-- Fasilitas --}}
            @php $fasilitas = collect($sections)->firstWhere('type', 'fasilitas'); @endphp
            @if($fasilitas)
                <div class="mb-8">
                    <div class="flex items-center gap-3 mb-4">
                        <span class="text-2xl">🏢</span>
                        <h2 class="text-xl font-bold text-slate-900">Fasilitas</h2>
                    </div>
                    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
                        @foreach($fasilitas['content'] as $line)
                            @php
                                $clean = ltrim($line, '- ');
                                $parts = explode(' — ', $clean, 2);
                                $name = $parts[0] ?? $clean;
                                $desc = $parts[1] ?? '';
                                $name = preg_replace('/\*\*(.*?)\*\*/', '$1', $name);
                            @endphp
                            <div class="bg-white rounded-xl shadow-sm p-5 hover:shadow-md transition">
                                <h3 class="font-semibold text-slate-900 mb-1">{{ $name }}</h3>
                                @if($desc)
                                    <p class="text-sm text-slate-500">{{ $desc }}</p>
                                @endif
                            </div>
                        @endforeach
                    </div>
                </div>
            @endif

            {{-- Koleksi --}}
            @php $koleksi = collect($sections)->firstWhere('type', 'koleksi'); @endphp
            @if($koleksi)
                <div class="bg-white rounded-xl shadow-sm p-6 mb-8">
                    <div class="flex items-center gap-3 mb-4">
                        <span class="text-2xl">📚</span>
                        <h2 class="text-xl font-bold text-slate-900">Koleksi</h2>
                    </div>
                    <div class="flex flex-wrap gap-2">
                        @foreach($koleksi['content'] as $line)
                            @php
                                $clean = ltrim($line, '- ');
                                $clean = preg_replace('/\*\*(.*?)\*\*/', '$1', $clean);
                            @endphp
                            <span class="inline-flex items-center px-4 py-2 bg-emerald-50 text-emerald-700 rounded-full text-sm font-medium">{{ $clean }}</span>
                        @endforeach
                    </div>
                </div>
            @endif

            {{-- Staf --}}
            @php $staf = collect($sections)->firstWhere('type', 'staf'); @endphp
            @if($staf)
                <div class="mb-8">
                    <div class="flex items-center gap-3 mb-4">
                        <span class="text-2xl">👥</span>
                        <h2 class="text-xl font-bold text-slate-900">Staf Perpustakaan</h2>
                    </div>
                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
                        @foreach($staf['content'] as $line)
                            @php
                                $clean = ltrim($line, '- ');
                                $clean = preg_replace('/\*\*(.*?)\*\*/', '$1', $clean);
                                $parts = explode(': ', $clean, 2);
                                $role = $parts[0] ?? '';
                                $name = $parts[1] ?? '';
                            @endphp
                            <div class="bg-white rounded-xl shadow-sm p-5 text-center">
                                <div class="w-14 h-14 bg-emerald-100 rounded-full flex items-center justify-center mx-auto mb-3">
                                    <span class="text-2xl">👤</span>
                                </div>
                                <h3 class="font-semibold text-slate-900">{{ $name }}</h3>
                                <p class="text-sm text-emerald-600">{{ $role }}</p>
                            </div>
                        @endforeach
                    </div>
                </div>
            @endif

            {{-- Kontak --}}
            @php $kontak = collect($sections)->firstWhere('type', 'kontak'); @endphp
            @if($kontak)
                <div class="bg-white rounded-xl shadow-sm p-6">
                    <div class="flex items-center gap-3 mb-4">
                        <span class="text-2xl">📞</span>
                        <h2 class="text-xl font-bold text-slate-900">Kontak</h2>
                    </div>
                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
                        @foreach($kontak['content'] as $line)
                            @php
                                $clean = ltrim($line, '- ');
                                $clean = preg_replace('/\*\*(.*?)\*\*/', '$1', $clean);
                                $parts = explode(': ', $clean, 2);
                                $label = $parts[0] ?? '';
                                $value = $parts[1] ?? '';
                                $icon = match(true) {
                                    str_contains(strtolower($label), 'telepon') || str_contains(strtolower($label), 'phone') => '📱',
                                    str_contains(strtolower($label), 'email') => '✉️',
                                    str_contains(strtolower($label), 'alamat') || str_contains(strtolower($label), 'address') => '📍',
                                    default => '📌',
                                };
                            @endphp
                            <div class="flex items-start gap-3">
                                <span class="text-xl mt-0.5">{{ $icon }}</span>
                                <div>
                                    <div class="text-xs font-medium text-slate-500">{{ $label }}</div>
                                    <div class="text-sm font-medium text-slate-900">{{ $value }}</div>
                                </div>
                            </div>
                        @endforeach
                    </div>
                </div>
            @endif

        @else
            <div class="bg-white rounded-xl shadow-sm p-12 text-center text-slate-500">
                Konten profil belum tersedia.
            </div>
        @endif
    </div>
</div>
