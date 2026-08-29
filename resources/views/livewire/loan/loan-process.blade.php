<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Proses Peminjaman</h1>
    </div>

    <div class="bg-white p-6 rounded-lg shadow max-w-2xl">
        @if($error)
            <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">{{ $error }}</div>
        @endif

        <!-- Cari Siswa -->
        <div class="mb-4 relative" x-data="{ open: false }" @click.outside="open = false">
            <label class="block text-sm font-medium text-gray-700 mb-1">Cari Siswa (NISN / Nama)</label>
            <input type="text" wire:model.live="searchNisn" placeholder="Ketik NISN atau nama siswa..."
                @focus="open = true"
                class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            @if($showResults && count($studentResults) > 0)
                <div x-show="open" class="absolute z-50 mt-1 w-full bg-white border border-gray-200 rounded-lg shadow-xl max-h-60 overflow-y-auto">
                    @foreach($studentResults as $s)
                        <button type="button" wire:click="selectStudent({{ $s['id'] }})"
                            class="w-full text-left px-4 py-3 hover:bg-blue-50 border-b border-gray-100 last:border-0">
                            <div class="font-medium text-gray-900 text-sm">{{ $s['name'] }}</div>
                            <div class="text-xs text-gray-500">NISN: {{ $s['nisn'] }} &middot; {{ $s['email'] }}</div>
                        </button>
                    @endforeach
                </div>
            @endif
        </div>

        @if($siswa)
            <div class="bg-blue-50 p-4 rounded mb-4">
                <div class="font-bold text-blue-900">{{ $siswa->name }}</div>
                <div class="text-sm text-blue-700">NISN: {{ $siswa->nisn }} | Email: {{ $siswa->email }}</div>
                <div class="text-sm text-blue-700 mt-1">Sedang dipinjam: <span class="font-bold">{{ $borrowedCount }}</span> / 3 buku</div>
                @if(count($activeLoans) > 0)
                    <div class="mt-2 text-sm text-blue-600">
                        @foreach($activeLoans as $al)
                            <div>- {{ $al['book']['title'] }} (jatuh tempo: {{ \Carbon\Carbon::parse($al['due_date'])->format('d M Y') }})</div>
                        @endforeach
                    </div>
                @endif
            </div>
        @endif

        <!-- Pilih Buku -->
        <div class="mb-4">
            <x-ui.search-select name="bookId" label="Pilih Buku" searchPlaceholder="Cari judul buku..."
                :options="$books->map(fn($b) => ['value' => $b->id, 'label' => $b->title . ' (stok: ' . $b->available_stock . ')'])->toArray()"
                :value="$bookId" />
        </div>

        <div class="flex justify-end gap-2 mt-6">
            <a href="{{ route(auth()->user()->isAdmin() ? 'admin.loans.index' : 'pustakawan.loans.index') }}"
                class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</a>
            <button wire:click="processLoan" wire:loading.attr="disabled"
                class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-700">
                <span wire:loading.remove wire:target="processLoan">Proses Pinjam</span>
                <span wire:loading wire:target="processLoan">Memproses...</span>
            </button>
        </div>
    </div>
</div>
