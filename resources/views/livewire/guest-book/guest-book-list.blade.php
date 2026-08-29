<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Pesan Masuk</h1>
    </div>

    @if(session('success'))
        <div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-4">{{ session('success') }}</div>
    @endif

    <!-- Filter -->
    <div class="bg-white p-4 rounded-lg shadow mb-4">
        <div class="flex flex-wrap gap-4">
            <div class="flex-1 min-w-[200px]">
                <input type="text" wire:model.live="search" placeholder="Cari nama atau pesan..."
                    class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
            </div>
            <div class="min-w-[150px]">
                <select wire:model.live="typeFilter" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                    <option value="">Semua Jenis</option>
                    <option value="saran">Saran</option>
                    <option value="kritik">Kritik</option>
                    <option value="testimonial">Testimonial</option>
                </select>
            </div>
            <div class="min-w-[150px]">
                <select wire:model.live="statusFilter" class="w-full px-3 py-2 border rounded focus:outline-none focus:border-blue-500">
                    <option value="">Semua Status</option>
                    <option value="approved">Disetujui</option>
                    <option value="pending">Menunggu</option>
                </select>
            </div>
        </div>
    </div>

    <!-- List -->
    <div class="space-y-4">
        @forelse($guestBooks as $item)
            <div class="bg-white p-4 rounded-lg shadow">
                <div class="flex justify-between items-start">
                    <div>
                        <div class="font-bold text-gray-900">{{ $item->name }}</div>
                        <div class="text-sm text-gray-500">
                            {{ $item->school_class ?? 'Umum' }} · {{ ucfirst($item->visit_type) }} · {{ $item->created_at->format('d M Y H:i') }}
                        </div>
                    </div>
                    <div class="flex gap-2">
                        @if($item->is_approved)
                            <span class="px-2 py-1 text-xs bg-green-100 text-green-800 rounded">Disetujui</span>
                        @else
                            <span class="px-2 py-1 text-xs bg-yellow-100 text-yellow-800 rounded">Menunggu</span>
                        @endif
                    </div>
                </div>
                <p class="mt-2 text-gray-700">{{ $item->message }}</p>
                <div class="mt-3 flex gap-2">
                    @if(!$item->is_approved)
                        <button wire:click="approve('{{ $item->id }}')"
                            class="text-green-600 hover:text-green-800 text-sm">Setujui</button>
                    @else
                        <button wire:click="reject('{{ $item->id }}')"
                            class="text-red-600 hover:text-red-800 text-sm">Tolak</button>
                    @endif
                </div>
            </div>
        @empty
            <div class="bg-white p-8 rounded-lg shadow text-center text-gray-500">Tidak ada data buku tamu.</div>
        @endforelse
    </div>

    <div class="mt-4">{{ $guestBooks->links() }}</div>
</div>
