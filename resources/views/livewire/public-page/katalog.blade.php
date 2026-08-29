<div>
    <div class="max-w-7xl mx-auto px-4 py-8">
        <h1 class="text-3xl font-bold text-gray-900 mb-2">Katalog Buku</h1>
        <p class="text-gray-600 mb-6">Temukan buku yang kamu inginkan</p>

        <!-- Search & Filter -->
        <div class="bg-white p-4 rounded-lg shadow mb-6">
            <div class="flex flex-wrap gap-4">
                <div class="flex-1 min-w-[200px]">
                    <input type="text" wire:model.live="search" placeholder="Cari judul, pengarang, ISBN..."
                        class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-blue-500">
                </div>
                <div class="min-w-[200px]">
                    <x-ui.search-select name="categoryId" placeholder="Semua Kategori" searchPlaceholder="Cari kategori..."
                        :options="$categories->map(fn($c) => ['value' => $c->id, 'label' => $c->name])->toArray()"
                        :value="$categoryId" />
                </div>
            </div>
        </div>

        <!-- Grid -->
        <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-6">
            @forelse($books as $book)
                <a href="{{ route('public.book', $book->id) }}" class="bg-white rounded-lg shadow hover:shadow-lg transition-shadow overflow-hidden">
                    <div class="h-48 bg-gradient-to-br from-blue-400 to-blue-600 flex items-center justify-center">
                        <span class="text-white text-4xl">📚</span>
                    </div>
                    <div class="p-4">
                        <div class="text-xs text-blue-600 mb-1">{{ $book->category->name }}</div>
                        <h3 class="font-bold text-gray-900 mb-1 line-clamp-2">{{ $book->title }}</h3>
                        <p class="text-sm text-gray-600 mb-2">{{ $book->author }}</p>
                        <div class="flex justify-between items-center">
                            <span class="text-xs text-gray-500">{{ $book->publisher }}, {{ $book->year }}</span>
                            <span class="text-xs px-2 py-1 rounded {{ $book->stock > 0 ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800' }}">
                                {{ $book->stock > 0 ? 'Tersedia' : 'Habis' }}
                            </span>
                        </div>
                    </div>
                </a>
            @empty
                <div class="col-span-full text-center py-12 text-gray-500">Tidak ada buku ditemukan.</div>
            @endforelse
        </div>

        <div class="mt-6">{{ $books->links() }}</div>
    </div>
</div>
