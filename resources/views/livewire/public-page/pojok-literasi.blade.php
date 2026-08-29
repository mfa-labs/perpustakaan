<div>
    <div class="max-w-7xl mx-auto px-4 py-8">
        <h1 class="text-3xl font-bold text-gray-900 mb-2">Pojok Literasi</h1>
        <p class="text-gray-600 mb-6">Karya-karya terbaik siswa SMP</p>

        <!-- Featured Works -->
        @if($featuredWorks->isNotEmpty())
            <div class="mb-8">
                <h2 class="text-xl font-semibold text-gray-900 mb-4">Karya Unggulan</h2>
                <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
                    @foreach($featuredWorks as $work)
                        <a href="{{ route('public.literary-work', $work->id) }}" class="bg-white rounded-lg shadow hover:shadow-lg transition-shadow overflow-hidden">
                            <div class="h-32 bg-gradient-to-br from-purple-400 to-indigo-600 flex items-center justify-center">
                                <span class="text-white text-3xl">✍️</span>
                            </div>
                            <div class="p-4">
                                <span class="text-xs px-2 py-1 rounded bg-purple-100 text-purple-800">{{ ucfirst($work->category) }}</span>
                                <h3 class="font-bold text-gray-900 mt-2 mb-1">{{ $work->title }}</h3>
                                <p class="text-sm text-gray-600">{{ $work->author_name }} {{ $work->author_class ? "({$work->author_class})" : '' }}</p>
                                <p class="text-sm text-gray-500 mt-2 line-clamp-2">{{ $work->excerpt ?? Str::limit(strip_tags($work->content), 100) }}</p>
                            </div>
                        </a>
                    @endforeach
                </div>
            </div>
        @endif

        <!-- Search & Filter -->
        <div class="bg-white p-4 rounded-lg shadow mb-6">
            <div class="flex flex-wrap gap-4">
                <div class="flex-1 min-w-[200px]">
                    <input type="text" wire:model.live="search" placeholder="Cari judul atau penulis..."
                        class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-purple-500">
                </div>
                <div class="min-w-[200px]">
                    <select wire:model.live="category" class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-purple-500">
                        <option value="">Semua Jenis</option>
                        <option value="cerpen">Cerpen</option>
                        <option value="puisi">Puisi</option>
                        <option value="esai">Esai</option>
                        <option value="review_buku">Review Buku</option>
                        <option value="artikel">Artikel</option>
                        <option value="lainnya">Lainnya</option>
                    </select>
                </div>
            </div>
        </div>

        <!-- Works Grid -->
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            @forelse($works as $work)
                <a href="{{ route('public.literary-work', $work->id) }}" class="bg-white rounded-lg shadow hover:shadow-lg transition-shadow overflow-hidden">
                    <div class="h-24 bg-gradient-to-br from-purple-300 to-indigo-500 flex items-center justify-center">
                        <span class="text-white text-2xl">✍️</span>
                    </div>
                    <div class="p-4">
                        <span class="text-xs px-2 py-1 rounded bg-purple-100 text-purple-800">{{ ucfirst($work->category) }}</span>
                        <h3 class="font-bold text-gray-900 mt-2 mb-1">{{ $work->title }}</h3>
                        <p class="text-sm text-gray-600">{{ $work->author_name }} {{ $work->author_class ? "({$work->author_class})" : '' }}</p>
                        <p class="text-sm text-gray-500 mt-2 line-clamp-3">{{ $work->excerpt ?? Str::limit(strip_tags($work->content), 120) }}</p>
                        <div class="text-xs text-gray-400 mt-3">{{ $work->published_at?->format('d M Y') }}</div>
                    </div>
                </a>
            @empty
                <div class="col-span-full text-center py-12 text-gray-500">Belum ada karya dipublikasikan.</div>
            @endforelse
        </div>

        <div class="mt-6">{{ $works->links() }}</div>

        <div class="mt-8 text-center">
            <a href="{{ route('public.literary-work.submit') }}" class="inline-block bg-purple-600 hover:bg-purple-700 text-white font-bold py-3 px-6 rounded-lg transition">
                Kirim Karya Kamu
            </a>
        </div>
    </div>
</div>
