<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{ $title ?? 'Perpustakaan Sekolah' }}</title>
    <script src="https://cdn.tailwindcss.com"></script>
    @livewireStyles
</head>
<body class="bg-gray-100 min-h-screen">
    <div class="flex min-h-screen">
        <!-- Sidebar -->
        <aside class="w-64 bg-gray-800 text-white flex-shrink-0">
            <div class="p-4">
                <h1 class="text-xl font-bold">Perpustakaan</h1>
                <p class="text-xs text-gray-400 mt-1">{{ auth()->user()->role }}</p>
            </div>
            <nav class="mt-2">
                @if(auth()->user()->isAdmin())
                    <a href="{{ route('admin.dashboard') }}" class="block px-4 py-2 hover:bg-gray-700">Dashboard</a>
                    <a href="{{ route('admin.books.index') }}" class="block px-4 py-2 hover:bg-gray-700">Buku</a>
                    <a href="{{ route('admin.categories.index') }}" class="block px-4 py-2 hover:bg-gray-700">Kategori</a>
                    <a href="{{ route('admin.loans.index') }}" class="block px-4 py-2 hover:bg-gray-700">Peminjaman</a>
                    <a href="{{ route('admin.fines.index') }}" class="block px-4 py-2 hover:bg-gray-700">Denda</a>
                    <a href="{{ route('admin.users.index') }}" class="block px-4 py-2 hover:bg-gray-700">Pengguna</a>
                    <a href="{{ route('admin.guest-books.index') }}" class="block px-4 py-2 hover:bg-gray-700">Buku Tamu</a>
                    <a href="{{ route('admin.visit-logs.index') }}" class="block px-4 py-2 hover:bg-gray-700">Log Kunjungan</a>
                @elseif(auth()->user()->isPustakawan())
                    <a href="{{ route('pustakawan.dashboard') }}" class="block px-4 py-2 hover:bg-gray-700">Dashboard</a>
                    <a href="{{ route('pustakawan.books.index') }}" class="block px-4 py-2 hover:bg-gray-700">Buku</a>
                    <a href="{{ route('pustakawan.loans.index') }}" class="block px-4 py-2 hover:bg-gray-700">Peminjaman</a>
                    <a href="{{ route('pustakawan.fines.index') }}" class="block px-4 py-2 hover:bg-gray-700">Denda</a>
                    <a href="{{ route('pustakawan.guest-books.index') }}" class="block px-4 py-2 hover:bg-gray-700">Buku Tamu</a>
                    <a href="{{ route('pustakawan.visit-logs.index') }}" class="block px-4 py-2 hover:bg-gray-700">Log Kunjungan</a>
                @else
                    <a href="{{ route('siswa.dashboard') }}" class="block px-4 py-2 hover:bg-gray-700">Dashboard</a>
                    <a href="{{ route('siswa.loans.index') }}" class="block px-4 py-2 hover:bg-gray-700">Peminjaman Saya</a>
                @endif
            </nav>
            <div class="absolute bottom-0 w-64 p-4">
                <form method="POST" action="{{ route('logout') }}">
                    @csrf
                    <button type="submit" class="w-full text-left px-4 py-2 hover:bg-gray-700 rounded">Logout</button>
                </form>
            </div>
        </aside>

        <!-- Main Content -->
        <main class="flex-1 p-6">
            @if(session('success'))
                <div class="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded mb-4">
                    {{ session('success') }}
                </div>
            @endif
            @if(session('error'))
                <div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
                    {{ session('error') }}
                </div>
            @endif
            {{ $slot }}
        </main>
    </div>
    @livewireScripts
</body>
</html>
