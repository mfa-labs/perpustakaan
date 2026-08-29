<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">{{ $announcementId ? 'Edit Pengumuman' : 'Tambah Pengumuman' }}</h1>
    </div>

    <form wire:submit.prevent="save" class="bg-white p-6 rounded-xl shadow-sm max-w-2xl space-y-4">
        <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Judul <span class="text-red-500">*</span></label>
            <input type="text" wire:model="title"
                class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 @error('title') border-red-500 @enderror">
            @error('title') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
        </div>

        <div>
            <label class="block text-sm font-medium text-gray-700 mb-1">Isi Pengumuman <span class="text-red-500">*</span></label>
            <textarea wire:model="content" rows="10"
                class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 @error('content') border-red-500 @enderror"></textarea>
            @error('content') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            <p class="text-xs text-gray-500 mt-1">Mendukung format Markdown</p>
        </div>

        <label class="flex items-center gap-2">
            <input type="checkbox" wire:model="is_published" class="rounded border-gray-300 text-blue-600 focus:ring-blue-500">
            <span class="text-sm font-medium text-gray-700">Publikasikan sekarang</span>
        </label>

        <div class="flex gap-3 pt-2">
            <button type="submit" class="bg-blue-600 hover:bg-blue-700 text-white px-5 py-2.5 rounded-lg text-sm font-medium">Simpan</button>
            <a href="{{ route('admin.announcements.index') }}" class="bg-gray-200 hover:bg-gray-300 text-gray-700 px-5 py-2.5 rounded-lg text-sm font-medium">Batal</a>
        </div>
    </form>
</div>
