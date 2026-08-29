<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Pengaturan</h1>
        <p class="text-gray-500 text-sm mt-1">Kelola pengaturan perpustakaan</p>
    </div>

    @if(session('success'))
        <div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded-lg mb-4">{{ session('success') }}</div>
    @endif

    <form wire:submit.prevent="save" class="space-y-6">
        <!-- Identitas -->
        <div class="bg-white rounded-xl shadow-sm p-6">
            <h2 class="text-lg font-semibold text-gray-900 mb-4">Identitas Perpustakaan</h2>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Nama Sekolah</label>
                    <input type="text" wire:model="school_name" value="{{ $school_name }}" class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
                </div>
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Nama Perpustakaan</label>
                    <input type="text" wire:model="library_name" value="{{ $library_name }}" class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
                </div>
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Alamat</label>
                    <input type="text" wire:model="address" value="{{ $address }}" class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
                </div>
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Telepon</label>
                    <input type="text" wire:model="phone" value="{{ $phone }}" class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
                </div>
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Email</label>
                    <input type="email" wire:model="email" value="{{ $email }}" class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
                </div>
            </div>
        </div>

        <!-- Jam Buka -->
        <div class="bg-white rounded-xl shadow-sm p-6">
            <h2 class="text-lg font-semibold text-gray-900 mb-4">Jam Buka</h2>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Senin - Jumat</label>
                    <input type="text" wire:model="opening_hours_weekday" value="{{ $opening_hours_weekday }}" placeholder="07.00 - 15.00" class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
                </div>
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Sabtu</label>
                    <input type="text" wire:model="opening_hours_saturday" value="{{ $opening_hours_saturday }}" placeholder="07.00 - 12.00" class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
                </div>
            </div>
        </div>

        <!-- Aturan Peminjaman -->
        <div class="bg-white rounded-xl shadow-sm p-6">
            <h2 class="text-lg font-semibold text-gray-900 mb-4">Aturan Peminjaman</h2>
            <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Max Pinjam</label>
                    <input type="number" wire:model="max_borrow" value="{{ $max_borrow }}" class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
                </div>
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Hari Pinjam</label>
                    <input type="number" wire:model="loan_days" value="{{ $loan_days }}" class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
                </div>
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Denda/Hari (Rp)</label>
                    <input type="number" wire:model="fine_per_day" value="{{ $fine_per_day }}" class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
                </div>
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Max Perpanjangan</label>
                    <input type="number" wire:model="max_extension" value="{{ $max_extension }}" class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500">
                </div>
            </div>
        </div>

        <!-- Konten Halaman -->
        <div class="bg-white rounded-xl shadow-sm p-6">
            <h2 class="text-lg font-semibold text-gray-900 mb-4">Konten Halaman Publik</h2>

            <div class="space-y-4">
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">SOP Perpustakaan</label>
                    <textarea wire:model="sop_content" rows="8" placeholder="Tulis SOP dalam format Markdown..."
                        class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 font-mono text-sm">{{ $sop_content }}</textarea>
                </div>

                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-1">Profil Perpustakaan</label>
                    <textarea wire:model="about_content" rows="8" placeholder="Tulis profil perpustakaan dalam format Markdown..."
                        class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 font-mono text-sm">{{ $about_content }}</textarea>
                </div>
            </div>
        </div>

        <!-- FAQ Dynamic Items -->
        <div class="bg-white rounded-xl shadow-sm p-6">
            <div class="flex items-center justify-between mb-4">
                <h2 class="text-lg font-semibold text-gray-900">FAQ (Pertanyaan & Jawaban)</h2>
                <button type="button" wire:click="addFaqItem"
                    class="text-sm text-blue-600 hover:text-blue-800 font-medium">+ Tambah Pertanyaan</button>
            </div>

            @if(count($faq_items) > 0)
                <div class="space-y-4">
                    @foreach($faq_items as $index => $item)
                        <div class="border border-gray-200 rounded-lg p-4">
                            <div class="flex items-center justify-between mb-2">
                                <span class="text-xs font-medium text-gray-500">Pertanyaan #{{ $index + 1 }}</span>
                                <button type="button" wire:click="removeFaqItem({{ $index }})"
                                    class="text-xs text-red-500 hover:text-red-700">Hapus</button>
                            </div>
                            <div class="space-y-3">
                                <input type="text" wire:model="faq_items.{{ $index }}.question" value="{{ $item['question'] ?? '' }}" placeholder="Pertanyaan..."
                                    class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 text-sm">
                                <textarea wire:model="faq_items.{{ $index }}.answer" rows="3" placeholder="Jawaban..."
                                    class="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 text-sm">{{ $item['answer'] ?? '' }}</textarea>
                            </div>
                        </div>
                    @endforeach
                </div>
            @else
                <p class="text-sm text-gray-500 text-center py-4">Belum ada pertanyaan. Klik "Tambah Pertanyaan" untuk menambahkan.</p>
            @endif
        </div>

        <div>
            <button type="submit" class="bg-blue-600 hover:bg-blue-700 text-white px-6 py-2.5 rounded-lg text-sm font-medium">Simpan Pengaturan</button>
        </div>
    </form>
</div>
