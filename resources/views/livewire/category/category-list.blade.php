<div>
    <div class="flex justify-between items-center mb-6">
        <h1 class="text-2xl font-bold">Manajemen Kategori</h1>
    </div>

    <!-- Add Form -->
    <div id="form" class="bg-white p-6 rounded-lg shadow mb-6">
        <h3 class="text-lg font-bold mb-4">Tambah Kategori</h3>
        <form action="{{ route('admin.categories.store') }}" method="POST" class="flex flex-wrap gap-4 items-end">
            @csrf
            <div class="flex-1 min-w-[200px]">
                <label class="block text-sm font-medium text-gray-700 mb-1">Nama <span class="text-red-500">*</span></label>
                <input type="text" name="name" value="{{ old('name') }}"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500 @error('name') border-red-500 @enderror">
                @error('name') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>
            <div class="flex-1 min-w-[200px]">
                <label class="block text-sm font-medium text-gray-700 mb-1">Deskripsi</label>
                <input type="text" name="description" value="{{ old('description') }}"
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>
            <button type="submit" class="bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded">Simpan</button>
        </form>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-lg shadow overflow-hidden">
        <table class="w-full">
            <thead class="bg-gray-50">
                <tr>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">No</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Nama</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Deskripsi</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Jumlah Buku</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Aksi</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
                @forelse($categories as $cat)
                    <tr class="hover:bg-gray-50">
                        <td class="px-4 py-3 text-sm text-gray-700">{{ ($categories->currentPage() - 1) * $categories->perPage() + $loop->iteration }}</td>
                        <td class="px-4 py-3 font-medium text-gray-900">{{ $cat->name }}</td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $cat->description ?? '-' }}</td>
                        <td class="px-4 py-3 text-center">
                            <span class="px-2 py-1 text-xs bg-blue-100 text-blue-800 rounded">{{ $cat->books_count }}</span>
                        </td>
                        <td class="px-4 py-3 text-center">
                            <div class="flex justify-center gap-2" x-data="{ showEdit: false }">
                                <!-- Edit Inline -->
                                <button @click="showEdit = !showEdit" class="text-blue-600 hover:text-blue-800 text-sm">Edit</button>
                                <template x-if="showEdit">
                                    <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
                                        <div class="bg-white p-6 rounded-lg shadow-lg w-96">
                                            <h3 class="text-lg font-bold mb-4">Edit Kategori</h3>
                                            <form action="{{ route('admin.categories.update', $cat->id) }}" method="POST">
                                                @csrf
                                                @method('PUT')
                                                <div class="mb-4">
                                                    <label class="block text-sm font-medium text-gray-700 mb-1">Nama</label>
                                                    <input type="text" name="name" value="{{ $cat->name }}" required
                                                        class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                                                </div>
                                                <div class="mb-4">
                                                    <label class="block text-sm font-medium text-gray-700 mb-1">Deskripsi</label>
                                                    <input type="text" name="description" value="{{ $cat->description ?? '' }}"
                                                        class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                                                </div>
                                                <div class="flex justify-end gap-2">
                                                    <button type="button" @click="showEdit = false" class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</button>
                                                    <button type="submit" class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-700">Simpan</button>
                                                </div>
                                            </form>
                                        </div>
                                    </div>
                                </template>
                                <!-- Delete -->
                                <form action="{{ route('admin.categories.destroy', $cat->id) }}" method="POST" class="inline"
                                    x-data="{ showDelete: false }">
                                    @csrf
                                    @method('DELETE')
                                    <button type="button" @click="showDelete = true" class="text-red-600 hover:text-red-800 text-sm">Hapus</button>
                                    <template x-if="showDelete">
                                        <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
                                            <div class="bg-white p-6 rounded-lg shadow-lg w-96">
                                                <h3 class="text-lg font-bold mb-4">Hapus Kategori?</h3>
                                                <p class="text-gray-600 mb-6">Apakah kamu yakin ingin menghapus kategori ini?</p>
                                                <div class="flex justify-end gap-2">
                                                    <button type="button" @click="showDelete = false" class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</button>
                                                    <button type="submit" class="px-4 py-2 bg-red-500 text-white rounded hover:bg-red-700">Hapus</button>
                                                </div>
                                            </div>
                                        </div>
                                    </template>
                                </form>
                            </div>
                        </td>
                    </tr>
                @empty
                    <tr>
                        <td colspan="5" class="px-4 py-8 text-center text-gray-500">Tidak ada kategori ditemukan.</td>
                    </tr>
                @endforelse
            </tbody>
        </table>
        <div class="p-4">
            {{ $categories->links() }}
        </div>
    </div>
</div>
