<div>
    <div class="max-w-md mx-auto">
        <!-- Header -->
        <div class="text-center mb-8">
            <div class="w-16 h-16 bg-emerald-100 rounded-2xl flex items-center justify-center mx-auto mb-4">
                <svg class="w-8 h-8 text-emerald-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
            </div>
            <h1 class="text-2xl font-bold text-gray-900">Check-In Kunjungan</h1>
            <p class="text-gray-500 text-sm mt-1">Absen kedatangan kamu di perpustakaan</p>
        </div>

        @if(session('success'))
            <div class="bg-emerald-50 border border-emerald-200 rounded-xl p-4 mb-6">
                <div class="flex items-center gap-3">
                    <svg class="w-5 h-5 text-emerald-600 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
                    <p class="text-sm text-emerald-700">{{ session('success') }}</p>
                </div>
            </div>
        @endif

        <!-- Tabs -->
        <div class="flex mb-6 bg-gray-100 rounded-xl p-1">
            <button wire:click="$set('tab', 'siswa')"
                class="flex-1 py-2.5 text-center rounded-lg text-sm font-medium transition {{ $tab === 'siswa' ? 'bg-white shadow-sm text-emerald-700' : 'text-gray-500 hover:text-gray-700' }}">
                <span class="flex items-center justify-center gap-2">
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 14l9-5-9-5-9 5 9 5z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 14l6.16-3.422a12.083 12.083 0 01.665 6.479A11.952 11.952 0 0012 20.055a11.952 11.952 0 00-6.824-2.998 12.078 12.078 0 01.665-6.479L12 14z"/></svg>
                    Siswa
                </span>
            </button>
            <button wire:click="$set('tab', 'umum')"
                class="flex-1 py-2.5 text-center rounded-lg text-sm font-medium transition {{ $tab === 'umum' ? 'bg-white shadow-sm text-emerald-700' : 'text-gray-500 hover:text-gray-700' }}">
                <span class="flex items-center justify-center gap-2">
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"/></svg>
                    Pengunjung
                </span>
            </button>
        </div>

        <!-- Form -->
        <form wire:submit.prevent="checkIn" class="bg-white rounded-2xl shadow-sm border border-gray-100 p-6">
            @if($tab === 'siswa')
                <div class="mb-5">
                    <label class="block text-sm font-medium text-gray-700 mb-2">NISN <span class="text-red-500">*</span></label>
                    <input type="text" wire:model="nisn" placeholder="Masukkan NISN kamu"
                        class="w-full px-4 py-3 border border-gray-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-emerald-500 focus:border-transparent text-sm @error('nisn') border-red-400 @enderror">
                    @error('nisn') <span class="text-red-500 text-xs mt-1 block">{{ $message }}</span> @enderror
                </div>
            @else
                <div class="mb-5">
                    <label class="block text-sm font-medium text-gray-700 mb-2">Nama Lengkap <span class="text-red-500">*</span></label>
                    <input type="text" wire:model="name" placeholder="Masukkan nama lengkap"
                        class="w-full px-4 py-3 border border-gray-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-emerald-500 focus:border-transparent text-sm @error('name') border-red-400 @enderror">
                    @error('name') <span class="text-red-500 text-xs mt-1 block">{{ $message }}</span> @enderror
                </div>
                <div class="mb-5">
                    <label class="block text-sm font-medium text-gray-700 mb-2">Instansi / Asal Sekolah</label>
                    <input type="text" wire:model="institution" placeholder="Contoh: SMAN 1 Jakarta"
                        class="w-full px-4 py-3 border border-gray-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-emerald-500 focus:border-transparent text-sm">
                </div>
            @endif

            <div class="mb-6">
                <label class="block text-sm font-medium text-gray-700 mb-2">Keterangan</label>
                <input type="text" wire:model="keterangan" placeholder="Contoh: Membaca, Meminjam buku"
                    class="w-full px-4 py-3 border border-gray-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-emerald-500 focus:border-transparent text-sm">
            </div>

            <button type="submit" wire:loading.attr="disabled"
                class="w-full bg-emerald-600 hover:bg-emerald-700 text-white font-semibold py-3 px-4 rounded-xl transition disabled:opacity-50 flex items-center justify-center gap-2">
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
                <span wire:loading.remove wire:target="checkIn">Check-In Sekarang</span>
                <span wire:loading wire:target="checkIn">Memproses...</span>
            </button>
        </form>

        <!-- Info -->
        <div class="mt-6 text-center">
            <p class="text-xs text-gray-400">Check-in kamu tercatat untuk keperluan statistik kunjungan perpustakaan.</p>
        </div>
    </div>
</div>
