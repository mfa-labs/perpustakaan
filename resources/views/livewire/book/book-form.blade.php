<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">{{ $bookId ? 'Edit Buku' : 'Tambah Buku' }}</h1>
    </div>

    <form wire:submit.prevent="save" class="bg-white p-6 rounded-lg shadow max-w-2xl">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <!-- Judul -->
            <div class="md:col-span-2">
                <label class="block text-sm font-medium text-gray-700 mb-1">Judul <span class="text-red-500">*</span></label>
                <input type="text" wire:model="title"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500 @error('title') border-red-500 @enderror">
                @error('title') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <!-- Pengarang -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Pengarang <span class="text-red-500">*</span></label>
                <input type="text" wire:model="author"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500 @error('author') border-red-500 @enderror">
                @error('author') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <!-- Penerbit -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Penerbit <span class="text-red-500">*</span></label>
                <input type="text" wire:model="publisher"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500 @error('publisher') border-red-500 @enderror">
                @error('publisher') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <!-- Tahun -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Tahun Terbit <span class="text-red-500">*</span></label>
                <input type="number" wire:model="year" min="1900" max="{{ date('Y') }}"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500 @error('year') border-red-500 @enderror">
                @error('year') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <!-- ISBN -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">ISBN <span class="text-red-500">*</span></label>
                <input type="text" wire:model="isbn"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500 @error('isbn') border-red-500 @enderror">
                @error('isbn') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <!-- Kategori -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Kategori <span class="text-red-500">*</span></label>
                <select wire:model="categoryId"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500 @error('categoryId') border-red-500 @enderror">
                    <option value="">Pilih Kategori</option>
                    @foreach($categories as $cat)
                        <option value="{{ $cat->id }}">{{ $cat->name }}</option>
                    @endforeach
                </select>
                @error('categoryId') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <!-- Edisi -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Edisi</label>
                <input type="text" wire:model="edition"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>

            <!-- Bahasa -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Bahasa <span class="text-red-500">*</span></label>
                <select wire:model="language"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                    <option value="Indonesia">Indonesia</option>
                    <option value="English">English</option>
                    <option value="Arab">Arab</option>
                </select>
            </div>

            <!-- Jumlah Halaman -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Jumlah Halaman</label>
                <input type="number" wire:model="page_count" min="1"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>

            <!-- Stok -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Stok <span class="text-red-500">*</span></label>
                <input type="number" wire:model="stock" min="0"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500 @error('stock') border-red-500 @enderror">
                @error('stock') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <!-- Cover -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Cover</label>
                <input type="file" wire:model="coverImage" accept="image/*"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                @if($existingCover && !$coverImage)
                    <img src="{{ Storage::url($existingCover) }}" class="mt-2 h-20 rounded">
                @endif
                @if($coverImage)
                    <img src="{{ $coverImage->temporaryUrl() }}" class="mt-2 h-20 rounded">
                @endif
                @error('coverImage') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <!-- Sinopsis -->
            <div class="md:col-span-2">
                <label class="block text-sm font-medium text-gray-700 mb-1">Sinopsis</label>
                <textarea wire:model="synopsis" rows="4"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500"></textarea>
            </div>
        </div>

        <div class="flex justify-end gap-2 mt-6">
            <a href="{{ route(auth()->user()->isAdmin() ? 'admin.books.index' : 'pustakawan.books.index') }}"
                class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</a>
            <button type="submit" wire:loading.attr="disabled"
                class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-700">
                <span wire:loading.remove wire:target="save">Simpan</span>
                <span wire:loading wire:target="save">Menyimpan...</span>
            </button>
        </div>
    </form>
</div>
