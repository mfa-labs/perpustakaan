<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Log Kunjungan</h1>
    </div>

    @if(session('success'))
        <div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-4">{{ session('success') }}</div>
    @endif

    <!-- Search -->
    <div class="bg-white p-4 rounded-lg shadow mb-4">
        <div class="flex-1">
            <input type="text" wire:model.live="search" placeholder="Cari nama atau NISN..."
                class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
        </div>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-lg shadow overflow-hidden">
        <table class="w-full">
            <thead class="bg-gray-50">
                <tr>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Nama</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">NISN / No. Identitas</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Instansi</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Jam Masuk</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Jam Keluar</th>
                    <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Keterangan</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Status</th>
                    <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Aksi</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-gray-200">
                @forelse($logs as $log)
                    <tr class="hover:bg-gray-50">
                        <td class="px-4 py-3 font-medium text-gray-900">{{ $log->name }}</td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $log->nisn ?? $log->identity_number ?? '-' }}</td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $log->institution ?? '-' }}</td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $log->entry_time->format('d M Y H:i') }}</td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $log->exit_time ? $log->exit_time->format('d M Y H:i') : '-' }}</td>
                        <td class="px-4 py-3 text-sm text-gray-700">{{ $log->keterangan ?? '-' }}</td>
                        <td class="px-4 py-3 text-center">
                            @if($log->isStillInside())
                                <span class="px-2 py-1 text-xs bg-green-100 text-green-800 rounded">Di Dalam</span>
                            @else
                                <span class="px-2 py-1 text-xs bg-gray-100 text-gray-800 rounded">Sudah Keluar</span>
                            @endif
                        </td>
                        <td class="px-4 py-3 text-center">
                            @if($log->isStillInside())
                                <button wire:click="checkOut('{{ $log->id }}')"
                                    class="text-blue-600 hover:text-blue-800 text-sm">Check-Out</button>
                            @else
                                <span class="text-gray-400 text-sm">-</span>
                            @endif
                        </td>
                    </tr>
                @empty
                    <tr>
                        <td colspan="8" class="px-4 py-8 text-center text-gray-500">Tidak ada data kunjungan.</td>
                    </tr>
                @endforelse
            </tbody>
        </table>
        <div class="p-4">{{ $logs->links() }}</div>
    </div>
</div>
