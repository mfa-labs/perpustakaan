<div>
    <div class="flex justify-between items-center mb-6">
        <h1 class="text-2xl font-bold">Daftar Buku</h1>
        <div class="flex gap-2">
            <a href="{{ route(auth()->user()->isAdmin() ? 'admin.books.import' : 'pustakawan.books.import') }}"
                class="bg-white border border-blue-500 text-blue-600 hover:bg-blue-50 font-bold py-2 px-4 rounded text-sm">
                Import CSV
            </a>
            <a href="{{ route(auth()->user()->isAdmin() ? 'admin.books.create' : 'pustakawan.books.create') }}"
                class="bg-blue-500 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded text-sm">
                + Tambah Buku
            </a>
        </div>
    </div>

    <!-- Search & Filter -->
    <div class="bg-white p-4 rounded-lg shadow mb-4">
        <div class="flex flex-wrap gap-4">
            <div class="flex-1 min-w-[200px]">
                <input type="text" wire:model.live="search" placeholder="Cari judul, pengarang, ISBN..."
                    class="w-full px-3 py-2 border border-gray-300 rounded focus:outline-none focus:border-blue-500">
            </div>
            <div class="min-w-[200px]">
                <x-ui.search-select name="categoryFilter" placeholder="Semua Kategori" searchPlaceholder="Cari kategori..."
                    :options="$categories->map(fn($c) => ['value' => $c->id, 'label' => $c->name])->toArray()"
                    :value="$categoryFilter" />
            </div>
        </div>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-lg shadow overflow-hidden">
        <table class="w-full">
            <thead class="bg-gray-50">
                <tr>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Judul</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Pengarang</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Kategori</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">ISBN</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Stok</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Aksi</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
                @forelse($books as $book)
                    <tr class="hover:bg-gray-50">
                        <td class="px-4 py-3">
                            <div class="font-medium text-gray-900">{{ $book->title }}</div>
                            <div class="text-sm text-gray-500">{{ $book->publisher }}, {{ $book->year }}</div>
                        </td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $book->author }}</td>
                        <td class="px-4 py-3">
                            <span class="px-2 py-1 text-xs bg-blue-100 text-blue-800 rounded">{{ $book->category->name }}</span>
                        </td>
                        <td class="px-4 py-3 text-sm text-gray-700 font-mono">{{ $book->isbn }}</td>
                        <td class="px-4 py-3 text-center">
                            <span class="px-2 py-1 text-xs rounded {{ $book->stock > 0 ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800' }}">
                                {{ $book->stock }}
                            </span>
                        </td>
                        <td class="px-4 py-3 text-center">
                            <div class="flex justify-center gap-2">
                                <a href="{{ route(auth()->user()->isAdmin() ? 'admin.books.edit' : 'pustakawan.books.edit', $book->id) }}"
                                    class="text-blue-600 hover:text-blue-800 text-sm">Edit</a>
                                <button wire:click="confirmDelete('{{ $book->id }}')"
                                    class="text-red-600 hover:text-red-800 text-sm">Hapus</button>
                            </div>
                        </td>
                    </tr>
                @empty
                    <tr>
                        <td colspan="6" class="px-4 py-8 text-center text-gray-500">Tidak ada buku ditemukan.</td>
                    </tr>
                @endforelse
            </tbody>
        </table>
        <div class="p-4">
            {{ $books->links() }}
        </div>
    </div>

    <!-- Delete Modal -->
    @if($showDeleteModal)
        <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
            <div class="bg-white p-6 rounded-lg shadow-lg w-96">
                <h3 class="text-lg font-bold mb-4">Hapus Buku?</h3>
                <p class="text-gray-600 mb-6">Apakah kamu yakin ingin menghapus buku ini?</p>
                <div class="flex justify-end gap-2">
                    <button wire:click="$set('showDeleteModal', false)"
                        class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</button>
                    <button wire:click="delete"
                        class="px-4 py-2 bg-red-500 text-white rounded hover:bg-red-700">Hapus</button>
                </div>
            </div>
        </div>
    @endif
</div>
