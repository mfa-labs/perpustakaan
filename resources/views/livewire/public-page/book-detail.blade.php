<div>
    <div class="max-w-4xl mx-auto px-4 py-8">
        <!-- Breadcrumb -->
        <div class="text-sm text-gray-500 mb-6">
            <a href="/" class="hover:text-blue-500">Beranda</a>
            <span class="mx-2">/</span>
            <a href="{{ route('public.katalog') }}" class="hover:text-blue-500">Katalog</a>
            <span class="mx-2">/</span>
            <span class="text-gray-900">{{ $book->title }}</span>
        </div>

        <div class="bg-white rounded-lg shadow overflow-hidden">
            <div class="md:flex">
                <!-- Cover -->
                <div class="md:w-1/3 bg-gradient-to-br from-blue-400 to-blue-600 flex items-center justify-center p-8">
                    <span class="text-white text-6xl">📚</span>
                </div>

                <!-- Info -->
                <div class="md:w-2/3 p-6">
                    <span class="px-3 py-1 text-xs bg-blue-100 text-blue-800 rounded-full">{{ $book->category->name }}</span>
                    <h1 class="text-2xl font-bold text-gray-900 mt-2">{{ $book->title }}</h1>
                    <p class="text-lg text-gray-600 mb-4">{{ $book->author }}</p>

                    <div class="grid grid-cols-2 gap-4 mb-4">
                        <div>
                            <div class="text-xs text-gray-500">Penerbit</div>
                            <div class="font-medium">{{ $book->publisher }}</div>
                        </div>
                        <div>
                            <div class="text-xs text-gray-500">Tahun Terbit</div>
                            <div class="font-medium">{{ $book->year }}</div>
                        </div>
                        <div>
                            <div class="text-xs text-gray-500">ISBN</div>
                            <div class="font-medium font-mono">{{ $book->isbn }}</div>
                        </div>
                        <div>
                            <div class="text-xs text-gray-500">Bahasa</div>
                            <div class="font-medium">{{ $book->language }}</div>
                        </div>
                        @if($book->edition)
                            <div>
                                <div class="text-xs text-gray-500">Edisi</div>
                                <div class="font-medium">{{ $book->edition }}</div>
                            </div>
                        @endif
                        @if($book->page_count)
                            <div>
                                <div class="text-xs text-gray-500">Jumlah Halaman</div>
                                <div class="font-medium">{{ $book->page_count }}</div>
                            </div>
                        @endif
                    </div>

                    <div class="mb-4">
                        <span class="text-sm px-3 py-1 rounded {{ $book->stock > 0 ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800' }}">
                            {{ $book->stock > 0 ? "Stok tersedia: {$book->stock}" : 'Stok habis' }}
                        </span>
                    </div>

                    @if($book->synopsis)
                        <div class="border-t pt-4 mt-4">
                            <h3 class="font-bold text-gray-900 mb-2">Sinopsis</h3>
                            <p class="text-gray-700 leading-relaxed">{{ $book->synopsis }}</p>
                        </div>
                    @endif
                </div>
            </div>
        </div>

        <div class="mt-6 text-center">
            <a href="{{ route('public.katalog') }}" class="text-blue-500 hover:text-blue-700 font-medium">&larr; Kembali ke Katalog</a>
        </div>
    </div>
</div>
