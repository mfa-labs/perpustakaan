<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">{{ $bookId ? 'Edit Buku' : 'Tambah Buku' }}</h1>
    </div>

    <form action="{{ $bookId ? route(auth()->user()->isAdmin() ? 'admin.books.update' : 'pustakawan.books.update', $bookId) : route(auth()->user()->isAdmin() ? 'admin.books.store' : 'pustakawan.books.store') }}"
        method="POST" enctype="multipart/form-data" class="bg-white p-6 rounded-lg shadow max-w-2xl">
        @csrf
        @if($bookId)
            @method('PUT')
        @endif

        @if($errors->any())
            <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
                @foreach($errors->all() as $e)
                    <div>{{ $e }}</div>
                @endforeach
            </div>
        @endif

        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <!-- Judul -->
            <div class="md:col-span-2">
                <label class="block text-sm font-medium text-gray-700 mb-1">Judul <span class="text-red-500">*</span></label>
                <input type="text" name="title" value="{{ old('title', $title) }}"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>

            <!-- Pengarang -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Pengarang <span class="text-red-500">*</span></label>
                <input type="text" name="author" value="{{ old('author', $author) }}"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>

            <!-- Penerbit -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Penerbit <span class="text-red-500">*</span></label>
                <input type="text" name="publisher" value="{{ old('publisher', $publisher) }}"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>

            <!-- Tahun -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Tahun Terbit <span class="text-red-500">*</span></label>
                <input type="number" name="year" value="{{ old('year', $year) }}" min="1900" max="{{ date('Y') }}"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>

            <!-- ISBN -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">ISBN <span class="text-red-500">*</span></label>
                <input type="text" name="isbn" value="{{ old('isbn', $isbn) }}"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>

            <!-- Kategori -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Kategori <span class="text-red-500">*</span></label>
                <select name="categoryId" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                    <option value="">-- Pilih Kategori --</option>
                    @foreach($categories as $c)
                        <option value="{{ $c->id }}" {{ old('categoryId', $categoryId) == $c->id ? 'selected' : '' }}>{{ $c->name }}</option>
                    @endforeach
                </select>
            </div>

            <!-- Edisi -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Edisi</label>
                <input type="text" name="edition" value="{{ old('edition', $edition) }}"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>

            <!-- Bahasa -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Bahasa <span class="text-red-500">*</span></label>
                <select name="language" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                    @foreach(['Indonesia', 'English', 'Arab'] as $lang)
                        <option value="{{ $lang }}" {{ old('language', $language) === $lang ? 'selected' : '' }}>{{ $lang }}</option>
                    @endforeach
                </select>
            </div>

            <!-- Jumlah Halaman -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Jumlah Halaman</label>
                <input type="number" name="page_count" value="{{ old('page_count', $page_count) }}" min="1"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>

            <!-- Stok -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Stok <span class="text-red-500">*</span></label>
                <input type="number" name="stock" value="{{ old('stock', $stock) }}" min="0"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>

            <!-- Cover -->
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Cover</label>
                <input type="file" name="coverImage" accept="image/*"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                @if($existingCover && !$coverImage)
                    <img src="{{ Storage::url($existingCover) }}" class="mt-2 h-20 rounded">
                @endif
            </div>

            <!-- Sinopsis -->
            <div class="md:col-span-2">
                <label class="block text-sm font-medium text-gray-700 mb-1">Sinopsis</label>
                <textarea name="synopsis" rows="4"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">{{ old('synopsis', $synopsis) }}</textarea>
            </div>
        </div>

        <div class="flex justify-end gap-2 mt-6">
            <a href="{{ route(auth()->user()->isAdmin() ? 'admin.books.index' : 'pustakawan.books.index') }}"
                class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</a>
            <button type="submit"
                class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-700">
                Simpan
            </button>
        </div>
    </form>
</div>
