<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">{{ $workId ? 'Edit Karya' : 'Tambah Karya' }}</h1>
    </div>

    <form wire:submit.prevent="save" class="bg-white p-6 rounded-lg shadow max-w-2xl">
        <div class="space-y-4">
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Nama Penulis <span class="text-red-500">*</span></label>
                <input type="text" wire:model="author_name"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-purple-500 @error('author_name') border-red-500 @enderror">
                @error('author_name') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Kelas</label>
                <input type="text" wire:model="author_class" placeholder="Contoh: IX A"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-purple-500">
            </div>

            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Judul Karya <span class="text-red-500">*</span></label>
                <input type="text" wire:model="title"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-purple-500 @error('title') border-red-500 @enderror">
                @error('title') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Jenis Karya <span class="text-red-500">*</span></label>
                <select wire:model="category"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-purple-500">
                    <option value="cerpen">Cerpen</option>
                    <option value="puisi">Puisi</option>
                    <option value="esai">Esai</option>
                    <option value="review_buku">Review Buku</option>
                    <option value="artikel">Artikel</option>
                    <option value="lainnya">Lainnya</option>
                </select>
            </div>

            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Isi Karya <span class="text-red-500">*</span></label>
                <textarea wire:model="content" rows="12"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-purple-500 @error('content') border-red-500 @enderror"></textarea>
                @error('content') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Ringkasan (opsional)</label>
                <textarea wire:model="excerpt" rows="3" placeholder="Ringkasan singkat untuk tampilan kartu"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-purple-500"></textarea>
            </div>

            <div class="flex gap-6">
                <label class="flex items-center gap-2">
                    <input type="checkbox" wire:model="is_approved" class="rounded">
                    <span class="text-sm">Disetujui</span>
                </label>
                <label class="flex items-center gap-2">
                    <input type="checkbox" wire:model="is_featured" class="rounded">
                    <span class="text-sm">Unggulan</span>
                </label>
            </div>
        </div>

        <div class="mt-6 flex gap-3">
            <button type="submit" class="bg-purple-600 hover:bg-purple-700 text-white px-4 py-2 rounded text-sm font-medium">Simpan</button>
            <a href="{{ route('admin.literary-works.index') }}" class="bg-gray-300 hover:bg-gray-400 text-gray-700 px-4 py-2 rounded text-sm font-medium">Batal</a>
        </div>
    </form>
</div>
