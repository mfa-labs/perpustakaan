<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{ $title ?? 'Perpustakaan Sekolah' }}</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <script>
      tailwind.config = {
        theme: {
          extend: {
            fontFamily: { sans: ['Inter', 'system-ui', 'sans-serif'] },
          }
        }
      }
    </script>
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap" rel="stylesheet">
    @livewireStyles
    <style>
        body { font-family: 'Inter', system-ui, sans-serif; }
        [x-cloak] { display: none !important; }
    </style>
</head>
<body class="bg-slate-50 min-h-screen">
    <!-- Navbar -->
    <nav class="bg-white border-b border-slate-200 sticky top-0 z-40">
        <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
            <div class="flex justify-between h-16">
                <div class="flex items-center gap-8">
                    <a href="/" class="flex items-center gap-2 font-bold text-slate-900 text-lg">
                        <span class="text-2xl">📚</span>
                        <span>Perpustakaan</span>
                    </a>
                    <div class="hidden md:flex items-center gap-1">
                        <a href="{{ route('public.katalog') }}" class="px-3 py-2 rounded-lg text-sm font-medium {{ request()->routeIs('public.katalog') ? 'text-blue-600 bg-blue-50' : 'text-slate-600 hover:text-slate-900 hover:bg-slate-50' }}">Katalog</a>
                        <a href="{{ route('public.literary-works') }}" class="px-3 py-2 rounded-lg text-sm font-medium {{ request()->routeIs('public.literary-works') || request()->routeIs('public.literary-work*') ? 'text-blue-600 bg-blue-50' : 'text-slate-600 hover:text-slate-900 hover:bg-slate-50' }}">Pojok Literasi</a>
                        <a href="{{ route('public.statistik') }}" class="px-3 py-2 rounded-lg text-sm font-medium {{ request()->routeIs('public.statistik') ? 'text-blue-600 bg-blue-50' : 'text-slate-600 hover:text-slate-900 hover:bg-slate-50' }}">Statistik</a>
                        <a href="{{ route('public.announcements') }}" class="px-3 py-2 rounded-lg text-sm font-medium {{ request()->routeIs('public.announcement*') ? 'text-blue-600 bg-blue-50' : 'text-slate-600 hover:text-slate-900 hover:bg-slate-50' }}">Pengumuman</a>
                        <a href="{{ route('public.sop') }}" class="px-3 py-2 rounded-lg text-sm font-medium {{ request()->routeIs('public.sop') ? 'text-blue-600 bg-blue-50' : 'text-slate-600 hover:text-slate-900 hover:bg-slate-50' }}">SOP</a>
                        <a href="{{ route('public.profil') }}" class="px-3 py-2 rounded-lg text-sm font-medium {{ request()->routeIs('public.profil') ? 'text-blue-600 bg-blue-50' : 'text-slate-600 hover:text-slate-900 hover:bg-slate-50' }}">Profil</a>
                        <a href="{{ route('public.faq') }}" class="px-3 py-2 rounded-lg text-sm font-medium {{ request()->routeIs('public.faq') ? 'text-blue-600 bg-blue-50' : 'text-slate-600 hover:text-slate-900 hover:bg-slate-50' }}">FAQ</a>
                        <a href="{{ route('public.contact') }}" class="px-3 py-2 rounded-lg text-sm font-medium {{ request()->routeIs('public.contact') ? 'text-blue-600 bg-blue-50' : 'text-slate-600 hover:text-slate-900 hover:bg-slate-50' }}">Hubungi Kami</a>
                    </div>
                </div>
                <div class="hidden md:flex items-center gap-3">
                    <a href="{{ route('login') }}" class="text-sm font-medium text-slate-600 hover:text-slate-900 px-3 py-2">Login</a>
                    <a href="{{ route('register') }}" class="bg-blue-600 hover:bg-blue-700 text-white text-sm font-medium px-4 py-2 rounded-lg transition">Daftar</a>
                </div>
                <!-- Mobile hamburger -->
                <div class="flex items-center md:hidden" x-data="{ open: false }">
                    <button @click="open = !open" class="p-2 rounded-lg text-slate-600 hover:bg-slate-100" aria-label="Menu">
                        <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path x-show="!open" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16"/>
                            <path x-show="open" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/>
                        </svg>
                    </button>
                    <div x-show="open" @click.outside="open = false" x-transition class="absolute top-16 right-0 w-full bg-white border-b border-slate-200 shadow-lg p-4 space-y-1 md:hidden">
                        <a href="{{ route('public.katalog') }}" class="block px-4 py-2.5 rounded-lg text-sm font-medium text-slate-700 hover:bg-slate-50">Katalog</a>
                        <a href="{{ route('public.literary-works') }}" class="block px-4 py-2.5 rounded-lg text-sm font-medium text-slate-700 hover:bg-slate-50">Pojok Literasi</a>
                        <a href="{{ route('public.statistik') }}" class="block px-4 py-2.5 rounded-lg text-sm font-medium text-slate-700 hover:bg-slate-50">Statistik</a>
                        <a href="{{ route('public.announcements') }}" class="block px-4 py-2.5 rounded-lg text-sm font-medium text-slate-700 hover:bg-slate-50">Pengumuman</a>
                        <a href="{{ route('public.sop') }}" class="block px-4 py-2.5 rounded-lg text-sm font-medium text-slate-700 hover:bg-slate-50">SOP</a>
                        <a href="{{ route('public.profil') }}" class="block px-4 py-2.5 rounded-lg text-sm font-medium text-slate-700 hover:bg-slate-50">Profil</a>
                        <a href="{{ route('public.faq') }}" class="block px-4 py-2.5 rounded-lg text-sm font-medium text-slate-700 hover:bg-slate-50">FAQ</a>
                        <a href="{{ route('public.contact') }}" class="block px-4 py-2.5 rounded-lg text-sm font-medium text-slate-700 hover:bg-slate-50">Hubungi Kami</a>
                        <div class="border-t border-slate-200 my-2"></div>
                        <a href="{{ route('login') }}" class="block px-4 py-2.5 rounded-lg text-sm font-medium text-slate-700 hover:bg-slate-50">Login</a>
                        <a href="{{ route('register') }}" class="block px-4 py-2.5 rounded-lg text-sm font-medium text-white bg-blue-600 hover:bg-blue-700 text-center">Daftar</a>
                    </div>
                </div>
            </div>
        </div>
    </nav>

    <!-- Content -->
    <main>
        {{ $slot }}
    </main>

    <!-- Footer -->
    <footer class="bg-slate-900 text-white mt-16">
        <div class="max-w-7xl mx-auto px-4 py-12">
            <div class="grid grid-cols-1 md:grid-cols-4 gap-8">
                <div>
                    <div class="flex items-center gap-2 font-bold text-lg mb-3">
                        <span class="text-2xl">📚</span>
                        <span>{{ \App\Models\Setting::getValue('library_name', 'Perpustakaan') }}</span>
                    </div>
                    <p class="text-sm text-slate-400">Mari gemar membaca, wujudkan generasi cerdas.</p>
                </div>
                <div>
                    <h3 class="font-semibold mb-3">Jam Buka</h3>
                    <p class="text-sm text-slate-400">Senin - Jumat: {{ \App\Models\Setting::getValue('opening_hours_weekday', '07.00 - 15.00') }}</p>
                    <p class="text-sm text-slate-400">Sabtu: {{ \App\Models\Setting::getValue('opening_hours_saturday', '07.00 - 12.00') }}</p>
                </div>
                <div>
                    <h3 class="font-semibold mb-3">Tautan</h3>
                    <ul class="text-sm text-slate-400 space-y-2">
                        <li><a href="{{ route('public.katalog') }}" class="hover:text-white transition">Katalog Buku</a></li>
                        <li><a href="{{ route('public.literary-works') }}" class="hover:text-white transition">Pojok Literasi</a></li>
                        <li><a href="{{ route('public.statistik') }}" class="hover:text-white transition">Statistik</a></li>
                        <li><a href="{{ route('public.sop') }}" class="hover:text-white transition">SOP</a></li>
                        <li><a href="{{ route('public.faq') }}" class="hover:text-white transition">FAQ</a></li>
                        <li><a href="{{ route('public.contact') }}" class="hover:text-white transition">Hubungi Kami</a></li>
                        <li><a href="{{ route('public.visit-log') }}" class="hover:text-white transition">Log Kunjungan</a></li>
                    </ul>
                </div>
                <div>
                    <h3 class="font-semibold mb-3">Kontak</h3>
                    <p class="text-sm text-slate-400">{{ \App\Models\Setting::getValue('address', '-') }}</p>
                    <p class="text-sm text-slate-400">{{ \App\Models\Setting::getValue('phone', '-') }}</p>
                    <p class="text-sm text-slate-400">{{ \App\Models\Setting::getValue('email', '-') }}</p>
                </div>
            </div>
            <div class="border-t border-slate-800 mt-8 pt-6 text-center text-sm text-slate-500">
                &copy; {{ date('Y') }} {{ \App\Models\Setting::getValue('school_name', 'Sekolah') }}. Hak cipta dilindungi.
            </div>
        </div>
    </footer>

    @livewireScripts
    <script>
        document.addEventListener('alpine:init', () => {
            Alpine.data('searchSelect', (name, options, initialValue) => ({
                open: false,
                search: '',
                selected: initialValue || '',
                init() {
                    this.$watch('selected', (val) => {
                        this.$wire.set(name, val);
                    });
                },
                get filtered() {
                    if (!this.search) return options;
                    const q = this.search.toLowerCase();
                    return options.filter(o => o.label.toLowerCase().includes(q));
                },
                get selectedLabel() {
                    const found = options.find(o => o.value == this.selected);
                    return found ? found.label : '';
                },
                select(val) {
                    this.selected = val;
                    this.open = false;
                    this.search = '';
                }
            }));
        });
    </script>
    <script defer src="https://cdn.jsdelivr.net/npm/@alpinejs/collapse@3.x.x/dist/cdn.min.js"></script>
    <script defer src="https://cdn.jsdelivr.net/npm/alpinejs@3.x.x/dist/cdn.min.js"></script>
</body>
</html>
