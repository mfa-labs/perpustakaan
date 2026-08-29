<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Proses Peminjaman</h1>
    </div>

    <form action="{{ route('loans.store') }}" method="POST" class="bg-white p-6 rounded-lg shadow max-w-2xl">
        @csrf

        @if($errors->any())
            <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
                @foreach($errors->all() as $e)
                    <div>{{ $e }}</div>
                @endforeach
            </div>
        @endif

        <!-- Pilih Siswa -->
        <div class="mb-4">
            <x-ui.search-select name="siswaId" label="Pilih Siswa" placeholder="-- Pilih Siswa --" searchPlaceholder="Ketik NISN atau nama..."
                :options="$students->map(fn($s) => ['value' => $s->id, 'label' => $s->nisn . ' - ' . $s->name])->toArray()" />
        </div>

        <!-- Pilih Buku -->
        <div class="mb-4">
            <x-ui.search-select name="bookId" label="Pilih Buku" placeholder="-- Pilih Buku --" searchPlaceholder="Ketik judul buku..."
                :options="$books->map(fn($b) => ['value' => $b->id, 'label' => $b->title . ' (stok: ' . $b->available_stock . ')'])->toArray()" />
        </div>

        <div class="flex justify-end gap-2 mt-6">
            <a href="{{ route(auth()->user()->isAdmin() ? 'admin.loans.index' : 'pustakawan.loans.index') }}"
                class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</a>
            <button type="submit"
                class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-700">
                Proses Pinjam
            </button>
        </div>
    </form>
</div>
