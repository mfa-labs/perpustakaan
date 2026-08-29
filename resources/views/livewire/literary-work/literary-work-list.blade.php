<div>
    <div class="flex justify-between items-center mb-6">
        <h1 class="text-2xl font-bold">Kelola Karya Sastra</h1>
        <a href="{{ route('admin.literary-works.create') }}" class="bg-purple-600 hover:bg-purple-700 text-white px-4 py-2 rounded text-sm font-medium">+ Tambah Karya</a>
    </div>

    @if(session('success'))
        <div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-4">{{ session('success') }}</div>
    @endif

    <!-- Filter -->
    <div class="bg-white p-4 rounded-lg shadow mb-4">
        <div class="flex flex-wrap gap-4">
            <div class="flex-1 min-w-[200px]">
                <input type="text" wire:model.live="search" placeholder="Cari judul atau penulis..."
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-purple-500">
            </div>
            <div class="min-w-[150px]">
                <select wire:model.live="categoryFilter" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-purple-500">
                    <option value="">Semua Jenis</option>
                    <option value="cerpen">Cerpen</option>
                    <option value="puisi">Puisi</option>
                    <option value="esai">Esai</option>
                    <option value="review_buku">Review Buku</option>
                    <option value="artikel">Artikel</option>
                    <option value="lainnya">Lainnya</option>
                </select>
            </div>
            <div class="min-w-[150px]">
                <select wire:model.live="statusFilter" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-purple-500">
                    <option value="">Semua Status</option>
                    <option value="approved">Disetujui</option>
                    <option value="pending">Menunggu</option>
                </select>
            </div>
        </div>
    </div>

    <!-- List -->
    <div class="space-y-4">
        @forelse($works as $work)
            <div class="bg-white p-4 rounded-lg shadow">
                <div class="flex justify-between items-start">
                    <div class="flex-1">
                        <div class="flex items-center gap-2">
                            <span class="text-xs px-2 py-1 rounded bg-purple-100 text-purple-800">{{ ucfirst($work->category) }}</span>
                            @if($work->is_featured)
                                <span class="text-xs px-2 py-1 rounded bg-yellow-100 text-yellow-800">Unggulan</span>
                            @endif
                        </div>
                        <div class="font-bold text-gray-900 mt-1">{{ $work->title }}</div>
                        <div class="text-sm text-gray-500">
                            {{ $work->author_name }} {{ $work->author_class ? "({$work->author_class})" : '' }} · {{ $work->created_at->format('d M Y') }}
                        </div>
                        <p class="text-sm text-gray-600 mt-1 line-clamp-2">{{ $work->excerpt ?? Str::limit(strip_tags($work->content), 150) }}</p>
                    </div>
                    <div class="flex gap-2 ml-4">
                        @if($work->is_approved)
                            <span class="px-2 py-1 text-xs bg-green-100 text-green-800 rounded">Disetujui</span>
                        @else
                            <span class="px-2 py-1 text-xs bg-yellow-100 text-yellow-800 rounded">Menunggu</span>
                        @endif
                    </div>
                </div>
                <div class="mt-3 flex gap-3 text-sm">
                    @if(!$work->is_approved)
                        <button wire:click="approve({{ $work->id }})" wire:confirm="Setujui karya ini?"
                            class="text-green-600 hover:text-green-800">Setujui</button>
                    @else
                        <button wire:click="reject({{ $work->id }})" wire:confirm="Tolak karya ini?"
                            class="text-red-600 hover:text-red-800">Tolak</button>
                    @endif
                    <button wire:click="toggleFeatured({{ $work->id }})"
                        class="text-yellow-600 hover:text-yellow-800">{{ $work->is_featured ? 'Hapus Unggulan' : 'Jadikan Unggulan' }}</button>
                    <a href="{{ route('admin.literary-works.edit', $work->id) }}" class="text-blue-600 hover:text-blue-800">Edit</a>
                    <button wire:click="delete({{ $work->id }})" wire:confirm="Hapus karya ini secara permanen?"
                        class="text-red-600 hover:text-red-800">Hapus</button>
                </div>
            </div>
        @empty
            <div class="bg-white p-8 rounded-lg shadow text-center text-gray-500">Tidak ada karya sastra.</div>
        @endforelse
    </div>

    <div class="mt-4">{{ $works->links() }}</div>
</div>
