<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Pengembalian Buku</h1>
    </div>

    <div class="bg-white p-6 rounded-lg shadow max-w-2xl">
        @if($error)
            <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">{{ $error }}</div>
        @endif

        <!-- Cari Peminjaman -->
        <div class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">ID Peminjaman</label>
            <div class="flex gap-2">
                <input type="text" wire:model="loanId" placeholder="Masukkan ID peminjaman..."
                    class="flex-1 px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                <button wire:click="searchLoan" class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-700">Cari</button>
            </div>
        </div>

        @if($selectedLoan)
            <div class="bg-gray-50 p-4 rounded mb-4">
                <div class="grid grid-cols-2 gap-4">
                    <div>
                        <div class="text-xs text-gray-500">Siswa</div>
                        <div class="font-bold">{{ $selectedLoan->user->name }}</div>
                        <div class="text-sm text-gray-600">NISN: {{ $selectedLoan->user->nisn }}</div>
                    </div>
                    <div>
                        <div class="text-xs text-gray-500">Buku</div>
                        <div class="font-bold">{{ $selectedLoan->book->title }}</div>
                    </div>
                    <div>
                        <div class="text-xs text-gray-500">Tgl Pinjam</div>
                        <div>{{ $selectedLoan->loan_date->format('d M Y') }}</div>
                    </div>
                    <div>
                        <div class="text-xs text-gray-500">Tgl Jatuh Tempo</div>
                        <div class="{{ $selectedLoan->isOverdue() ? 'text-red-600 font-bold' : '' }}">
                            {{ $selectedLoan->due_date->format('d M Y') }}
                        </div>
                    </div>
                </div>
                @if($selectedLoan->isOverdue())
                    <div class="mt-3 p-3 bg-red-100 rounded">
                        <div class="text-red-800 font-bold">Terlambat {{ $selectedLoan->days_overdue }} hari</div>
                        <div class="text-red-700 text-sm">Denda: Rp {{ number_format($selectedLoan->days_overdue * 500, 0, ',', '.') }}</div>
                    </div>
                @endif
            </div>

            <div class="flex justify-end">
                <button wire:click="confirmReturn"
                    class="px-4 py-2 bg-green-500 text-white rounded hover:bg-green-700">Proses Pengembalian</button>
            </div>
        @endif
    </div>

    <!-- Confirm Modal -->
    @if($showConfirmModal)
        <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
            <div class="bg-white p-6 rounded-lg shadow-lg w-96">
                <h3 class="text-lg font-bold mb-4">Konfirmasi Pengembalian</h3>
                <p class="text-gray-600 mb-6">Yakin ingin memproses pengembalian buku ini?</p>
                <div class="flex justify-end gap-2">
                    <button wire:click="$set('showConfirmModal', false)" class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</button>
                    <button wire:click="processReturn" class="px-4 py-2 bg-green-500 text-white rounded hover:bg-green-700">Ya, Kembalikan</button>
                </div>
            </div>
        </div>
    @endif
</div>
