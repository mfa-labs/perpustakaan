<div>
    <div class="max-w-4xl mx-auto px-4 py-8">
        <h1 class="text-3xl font-bold text-gray-900 mb-2">Pengumuman</h1>
        <p class="text-gray-600 mb-8">Informasi dan pengumuman terbaru dari perpustakaan</p>

        <div class="space-y-4">
            @forelse($announcements as $item)
                <a href="{{ route('public.announcement', $item->id) }}" class="block bg-white rounded-xl shadow-sm hover:shadow-md transition-shadow p-6">
                    <div class="flex items-start justify-between">
                        <div class="flex-1">
                            <h2 class="text-lg font-semibold text-gray-900 mb-1">{{ $item->title }}</h2>
                            <p class="text-sm text-gray-500 mb-3">{{ $item->published_at?->format('d M Y') }}</p>
                            <p class="text-gray-600 line-clamp-2">{{ \Illuminate\Support\Str::limit(strip_tags($item->content), 200) }}</p>
                        </div>
                        <svg class="w-5 h-5 text-gray-400 mt-1 ml-4 flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/>
                        </svg>
                    </div>
                </a>
            @empty
                <div class="bg-white rounded-xl shadow-sm p-12 text-center text-gray-500">
                    Belum ada pengumuman.
                </div>
            @endforelse
        </div>

        <div class="mt-6">{{ $announcements->links() }}</div>
    </div>
</div>
