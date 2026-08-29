<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Proses Pembayaran Denda</h1>
    </div>

    <div class="bg-white p-6 rounded-lg shadow max-w-2xl">
        @if($error)
            <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">{{ $error }}</div>
        @endif

        <div class="mb-4">
            <label class="block text-sm font-medium text-gray-700 mb-1">ID Denda</label>
            <div class="flex gap-2">
                <input type="text" wire:model="fineId" placeholder="Masukkan ID denda..."
                    class="flex-1 px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                <button wire:click="searchFine" class="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-700">Cari</button>
            </div>
        </div>

        @if($fine)
            <div class="bg-gray-50 p-4 rounded mb-4">
                <div class="grid grid-cols-2 gap-4">
                    <div>
                        <div class="text-xs text-gray-500">Siswa</div>
                        <div class="font-bold">{{ $fine->user->name }}</div>
                        <div class="text-sm text-gray-600">NISN: {{ $fine->user->nisn }}</div>
                    </div>
                    <div>
                        <div class="text-xs text-gray-500">Buku</div>
                        <div class="font-bold">{{ $fine->loan->book->title }}</div>
                    </div>
                    <div>
                        <div class="text-xs text-gray-500">Jumlah Denda</div>
                        <div class="text-xl font-bold text-red-600">Rp {{ number_format($fine->amount, 0, ',', '.') }}</div>
                    </div>
                    <div>
                        <div class="text-xs text-gray-500">Status</div>
                        <span class="px-2 py-1 text-xs bg-red-100 text-red-800 rounded">Belum Bayar</span>
                    </div>
                </div>
            </div>

            <div class="flex justify-end">
                <button wire:click="confirmPay"
                    class="px-4 py-2 bg-green-500 text-white rounded hover:bg-green-700">Tandai Lunas</button>
            </div>
        @endif
    </div>

    @if($showConfirmModal)
        <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
            <div class="bg-white p-6 rounded-lg shadow-lg w-96">
                <h3 class="text-lg font-bold mb-4">Konfirmasi Pembayaran</h3>
                <p class="text-gray-600 mb-6">Tandai denda ini sebagai lunas?</p>
                <div class="flex justify-end gap-2">
                    <button wire:click="$set('showConfirmModal', false)" class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</button>
                    <button wire:click="processPay" class="px-4 py-2 bg-green-500 text-white rounded hover:bg-green-700">Ya, Lunas</button>
                </div>
            </div>
        </div>
    @endif
</div>
