<div>
    <h1 class="text-2xl font-bold mb-6">Dashboard Admin</h1>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <div class="bg-white p-4 rounded-lg shadow">
            <h3 class="text-gray-500 text-sm">Total Buku</h3>
            <p class="text-2xl font-bold">{{ $totalBooks }}</p>
        </div>
        <div class="bg-white p-4 rounded-lg shadow">
            <h3 class="text-gray-500 text-sm">Total Pengguna</h3>
            <p class="text-2xl font-bold">{{ $totalUsers }}</p>
        </div>
        <div class="bg-white p-4 rounded-lg shadow">
            <h3 class="text-gray-500 text-sm">Peminjaman Aktif</h3>
            <p class="text-2xl font-bold">{{ $activeLoans }}</p>
        </div>
        <div class="bg-white p-4 rounded-lg shadow">
            <h3 class="text-gray-500 text-sm">Denda Belum Bayar</h3>
            <p class="text-2xl font-bold">Rp {{ number_format($unpaidFines, 0, ',', '.') }}</p>
        </div>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-6">
        <div class="bg-white p-4 rounded-lg shadow">
            <h3 class="text-gray-500 text-sm">Pustakawan</h3>
            <p class="text-2xl font-bold">{{ $activeLibrarians }}</p>
        </div>
        <div class="bg-white p-4 rounded-lg shadow">
            <h3 class="text-gray-500 text-sm">Siswa</h3>
            <p class="text-2xl font-bold">{{ $activeStudents }}</p>
        </div>
        <div class="bg-white p-4 rounded-lg shadow">
            <h3 class="text-gray-500 text-sm">Pinjam Minggu Ini</h3>
            <p class="text-2xl font-bold">{{ $weeklyLoans }}</p>
        </div>
        <div class="bg-white p-4 rounded-lg shadow">
            <h3 class="text-gray-500 text-sm">Pinjam Bulan Ini</h3>
            <p class="text-2xl font-bold">{{ $monthlyLoans }}</p>
        </div>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
        <div class="bg-white p-4 rounded-lg shadow">
            <h3 class="text-gray-500 text-sm">Peminjaman Hari Ini</h3>
            <p class="text-2xl font-bold">{{ $todayLoans }}</p>
        </div>
        <div class="bg-white p-4 rounded-lg shadow">
            <h3 class="text-gray-500 text-sm">Buku Terlambat</h3>
            <p class="text-2xl font-bold text-red-600">{{ $overdueLoans }}</p>
        </div>
        <div class="bg-white p-4 rounded-lg shadow">
            <h3 class="text-gray-500 text-sm">Kunjungan Hari Ini</h3>
            <p class="text-2xl font-bold">{{ $todayVisits }}</p>
        </div>
    </div>
</div>
