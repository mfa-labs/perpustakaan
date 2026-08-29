<div>
    <div class="flex justify-between items-center mb-6">
        <h1 class="text-2xl font-bold">Pengumuman</h1>
        <a href="{{ route('admin.announcements.create') }}" class="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-lg text-sm font-medium">+ Tambah Pengumuman</a>
    </div>

    @if(session('success'))
        <div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded-lg mb-4">{{ session('success') }}</div>
    @endif

    <div class="bg-white rounded-xl shadow-sm mb-4">
        <div class="p-4">
            <input type="text" wire:model.live="search" placeholder="Cari pengumuman..."
                class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
        </div>
    </div>

    <div class="space-y-4">
        @forelse($announcements as $item)
            <div class="bg-white rounded-xl shadow-sm p-4">
                <div class="flex justify-between items-start">
                    <div class="flex-1">
                        <div class="flex items-center gap-2 mb-1">
                            <h3 class="font-semibold text-gray-900">{{ $item->title }}</h3>
                            @if($item->is_published)
                                <span class="px-2 py-0.5 text-xs rounded-full bg-green-100 text-green-800">Dipublikasikan</span>
                            @else
                                <span class="px-2 py-0.5 text-xs rounded-full bg-yellow-100 text-yellow-800">Draft</span>
                            @endif
                        </div>
                        <p class="text-sm text-gray-500">{{ $item->published_at?->format('d M Y H:i') ?? 'Belum dipublikasikan' }}</p>
                        <p class="text-sm text-gray-600 mt-1 line-clamp-2">{{ \Illuminate\Support\Str::limit(strip_tags($item->content), 150) }}</p>
                    </div>
                    <div class="flex gap-3 text-sm ml-4">
                        <button wire:click="togglePublish({{ $item->id }})"
                            class="{{ $item->is_published ? 'text-yellow-600 hover:text-yellow-800' : 'text-green-600 hover:text-green-800' }}">
                            {{ $item->is_published ? 'Arsipkan' : 'Publikasikan' }}
                        </button>
                        <a href="{{ route('admin.announcements.edit', $item->id) }}" class="text-blue-600 hover:text-blue-800">Edit</a>
                        <button wire:click="delete({{ $item->id }})" wire:confirm="Hapus pengumuman ini?"
                            class="text-red-600 hover:text-red-800">Hapus</button>
                    </div>
                </div>
            </div>
        @empty
            <div class="bg-white rounded-xl shadow-sm p-8 text-center text-gray-500">Tidak ada pengumuman.</div>
        @endforelse
    </div>

    <div class="mt-4">{{ $announcements->links() }}</div>
</div>
