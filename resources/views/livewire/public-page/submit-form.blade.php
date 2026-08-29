<div>
    <div class="max-w-2xl mx-auto px-4 py-8">
        <h1 class="text-3xl font-bold text-gray-900 mb-2">Kirim Karya</h1>
        <p class="text-gray-600 mb-6">Tulis karyamu dan bagikan untuk dibaca orang lain</p>

        @if(session('success'))
            <div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-4">{{ session('success') }}</div>
        @endif

        <form wire:submit.prevent="submit" class="bg-white p-6 rounded-lg shadow space-y-4">
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Nama Penulis <span class="text-red-500">*</span></label>
                <input type="text" wire:model="author_name" placeholder="Nama lengkap kamu"
                    class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-purple-500 @error('author_name') border-red-500 @enderror">
                @error('author_name') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Kelas</label>
                <input type="text" wire:model="author_class" placeholder="Contoh: IX A"
                    class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-purple-500">
            </div>

            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Judul Karya <span class="text-red-500">*</span></label>
                <input type="text" wire:model="title" placeholder="Judul karya kamu"
                    class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-purple-500 @error('title') border-red-500 @enderror">
                @error('title') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Jenis Karya <span class="text-red-500">*</span></label>
                <select wire:model="category"
                    class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-purple-500 @error('category') border-red-500 @enderror">
                    <option value="cerpen">Cerpen</option>
                    <option value="puisi">Puisi</option>
                    <option value="esai">Esai</option>
                    <option value="review_buku">Review Buku</option>
                    <option value="artikel">Artikel</option>
                    <option value="lainnya">Lainnya</option>
                </select>
                @error('category') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Isi Karya <span class="text-red-500">*</span></label>
                <textarea wire:model="content" rows="12" placeholder="Tulis karya kamu di sini..."
                    class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-purple-500 @error('content') border-red-500 @enderror"></textarea>
                @error('content') <span class="text-red-500 text-xs">{{ $message }}</span> @enderror
            </div>

            <div class="bg-blue-50 border border-blue-200 rounded-lg p-4 text-sm text-blue-800">
                Karya yang dikirim akan ditinjau oleh admin sebelum dipublikasikan.
            </div>

            <button type="submit" class="w-full bg-purple-600 hover:bg-purple-700 text-white font-bold py-3 px-4 rounded-lg transition">
                Kirim Karya
            </button>
        </form>
    </div>
</div>
