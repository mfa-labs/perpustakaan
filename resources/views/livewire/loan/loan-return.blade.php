<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Pengembalian Buku</h1>
    </div>

    @if(session('success'))
        <div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-4">{{ session('success') }}</div>
    @endif

    @if($error)
        <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">{{ $error }}</div>
    @endif

    <!-- Search -->
    <div class="bg-white p-4 rounded-lg shadow mb-4">
        <input type="text" wire:model.live="search" placeholder="Cari nama siswa, NISN, atau judul buku..."
            class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
    </div>

    <!-- Active Loans List -->
    <div class="bg-white rounded-lg shadow overflow-hidden mb-4">
        <table class="w-full">
            <thead class="bg-gray-50">
                <tr>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">ID</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Siswa</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Buku</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Tgl Pinjam</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Jatuh Tempo</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Pilih</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
                @forelse($activeLoans as $loan)
                    <tr wire:click="selectLoan({{ $loan->id }})"
                        class="cursor-pointer hover:bg-blue-50 {{ $selectedLoanId === $loan->id ? 'bg-blue-100' : '' }}">
                        <td class="px-4 py-3 text-sm font-mono">#{{ $loan->id }}</td>
                        <td class="px-4 py-3">
                            <div class="text-sm font-medium">{{ $loan->user->name }}</div>
                            <div class="text-xs text-gray-500">NISN: {{ $loan->user->nisn }}</div>
                        </td>
                        <td class="px-4 py-3 text-sm">{{ $loan->book->title }}</td>
                        <td class="px-4 py-3 text-sm">{{ $loan->loan_date->format('d M Y') }}</td>
                        <td class="px-4 py-3 text-sm {{ $loan->isOverdue() ? 'text-red-600 font-bold' : '' }}">
                            {{ $loan->due_date->format('d M Y') }}
                            @if($loan->isOverdue())
                                <span class="text-xs text-red-500 ml-1">(terlambat {{ $loan->days_overdue }} hari)</span>
                            @endif
                        </td>
                        <td class="px-4 py-3 text-center">
                            @if($selectedLoanId === $loan->id)
                                <span class="text-blue-600 font-bold">✓ Dipilih</span>
                            @else
                                <span class="text-gray-400">Pilih</span>
                            @endif
                        </td>
                    </tr>
                @empty
                    <tr>
                        <td colspan="6" class="px-4 py-8 text-center text-gray-500">Tidak ada peminjaman aktif.</td>
                    </tr>
                @endforelse
            </tbody>
        </table>
    </div>

    <!-- Detail & Proses -->
    @if($selectedLoan)
        <div class="bg-white p-6 rounded-lg shadow">
            <h3 class="font-bold text-lg mb-4">Detail Peminjaman #{{ $selectedLoan->id }}</h3>
            <div class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-4">
                <div>
                    <div class="text-xs text-gray-500">Siswa</div>
                    <div class="font-medium">{{ $selectedLoan->user->name }}</div>
                </div>
                <div>
                    <div class="text-xs text-gray-500">Buku</div>
                    <div class="font-medium">{{ $selectedLoan->book->title }}</div>
                </div>
                <div>
                    <div class="text-xs text-gray-500">Tgl Pinjam</div>
                    <div>{{ $selectedLoan->loan_date->format('d M Y') }}</div>
                </div>
                <div>
                    <div class="text-xs text-gray-500">Jatuh Tempo</div>
                    <div class="{{ $selectedLoan->isOverdue() ? 'text-red-600 font-bold' : '' }}">
                        {{ $selectedLoan->due_date->format('d M Y') }}
                    </div>
                </div>
            </div>

            @if($selectedLoan->isOverdue())
                <div class="bg-red-50 p-3 rounded mb-4">
                    <span class="text-red-700 font-bold">Terlambat {{ $selectedLoan->days_overdue }} hari</span>
                    <span class="text-red-600"> — Denda: Rp {{ number_format($selectedLoan->days_overdue * 500, 0, ',', '.') }}</span>
                </div>
            @endif

            <div class="flex justify-end">
                <button wire:click="confirmReturn"
                    class="px-6 py-2 bg-green-500 text-white rounded hover:bg-green-700 font-bold">
                    Proses Pengembalian
                </button>
            </div>
        </div>
    @endif

    <!-- Confirm Modal -->
    @if($showConfirmModal)
        <div class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
            <div class="bg-white p-6 rounded-lg shadow-lg w-96">
                <h3 class="text-lg font-bold mb-4">Konfirmasi Pengembalian</h3>
                <p class="text-gray-600 mb-2">Kembalikan buku <strong>{{ $selectedLoan?->book?->title }}</strong>?</p>
                @if($selectedLoan?->isOverdue())
                    <p class="text-red-600 mb-4">Denda terlambat: <strong>Rp {{ number_format($selectedLoan->days_overdue * 500, 0, ',', '.') }}</strong></p>
                @else
                    <p class="text-gray-600 mb-4">Tidak ada denda.</p>
                @endif
                <div class="flex justify-end gap-2">
                    <button wire:click="$set('showConfirmModal', false)" class="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400">Batal</button>
                    <button wire:click="processReturn" class="px-4 py-2 bg-green-500 text-white rounded hover:bg-green-700">Ya, Kembalikan</button>
                </div>
            </div>
        </div>
    @endif
</div>
