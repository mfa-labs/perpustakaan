<x-layouts.public title="Beranda — Perpustakaan Sekolah">
    <div class="max-w-7xl mx-auto px-4 py-12">
        <!-- Hero -->
        <div class="text-center mb-12">
            <h1 class="text-4xl font-bold text-gray-900 mb-4">Perpustakaan Sekolah</h1>
            <p class="text-xl text-gray-600 mb-8">Mari gemar membaca, wujudkan generasi cerdas</p>
            <a href="{{ route('login') }}" class="bg-blue-500 hover:bg-blue-700 text-white font-bold py-3 px-8 rounded-lg text-lg">
                Login untuk Meminjam
            </a>
        </div>

        <!-- Info Cards -->
        <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-12">
            <div class="bg-white p-6 rounded-lg shadow text-center">
                <div class="text-4xl mb-3">📚</div>
                <h3 class="text-lg font-bold mb-2">Katalog Buku</h3>
                <p class="text-gray-600">Tersedia ribuan buku untuk menambah wawasan</p>
            </div>
            <div class="bg-white p-6 rounded-lg shadow text-center">
                <div class="text-4xl mb-3">📖</div>
                <h3 class="text-lg font-bold mb-2">Pinjam Mudah</h3>
                <p class="text-gray-600">Pinjam buku dengan mudah langsung dari perpustakaan</p>
            </div>
            <div class="bg-white p-6 rounded-lg shadow text-center">
                <div class="text-4xl mb-3">🎓</div>
                <h3 class="text-lg font-bold mb-2">Untuk Siswa</h3>
                <p class="text-gray-600">Daftar pakai NISN, langsung bisa pinjam</p>
            </div>
        </div>

        <!-- Jam Buka -->
        <div class="bg-white p-6 rounded-lg shadow max-w-md mx-auto text-center">
            <h3 class="text-lg font-bold mb-3">Jam Buka Perpustakaan</h3>
            <p class="text-gray-600">Senin - Jumat: 07.00 - 15.00</p>
            <p class="text-gray-600">Sabtu: 07.00 - 12.00</p>
        </div>
    </div>
</x-layouts.public>
