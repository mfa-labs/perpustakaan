<x-layouts.app :title="$title ?? 'Import Data Siswa'">
<div class="p-6">
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Import Data Siswa</h1>
        <p class="text-gray-500 text-sm mt-1">Upload file CSV untuk menambah siswa secara massal</p>
    </div>

    @if(session('success'))
        <div class="bg-green-50 border border-green-200 rounded-xl p-6 mb-6">
            <div class="flex items-center gap-3">
                <span class="text-3xl">✅</span>
                <div>
                    <h3 class="font-semibold text-green-900">Import Selesai!</h3>
                    <p class="text-sm text-green-700">{{ session('success') }}</p>
                </div>
            </div>
            <a href="{{ route(auth()->user()->isAdmin() ? 'admin.users.index' : 'pustakawan.users.index') }}"
                class="inline-block mt-3 text-sm font-medium text-green-700 hover:text-green-900">
                ← Lihat Daftar Siswa
            </a>
        </div>
    @elseif(session('error'))
        <div class="bg-red-50 border border-red-200 rounded-xl p-6 mb-6">
            <div class="flex items-center gap-3">
                <span class="text-3xl">❌</span>
                <div>
                    <h3 class="font-semibold text-red-900">Import Gagal</h3>
                    <p class="text-sm text-red-700">{{ session('error') }}</p>
                </div>
            </div>
        </div>
    @else
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div class="bg-white rounded-xl shadow-sm p-6">
                <div class="flex items-center gap-3 mb-4">
                    <div class="w-10 h-10 bg-purple-100 rounded-lg flex items-center justify-center">
                        <span class="text-purple-600 text-lg font-bold">1</span>
                    </div>
                    <div>
                        <h3 class="font-semibold text-gray-900">Download Template</h3>
                        <p class="text-xs text-gray-500">Unduh format CSV</p>
                    </div>
                </div>
                <p class="text-sm text-gray-600 mb-4">Download template CSV lalu isi data siswa sesuai format.</p>
                <a href="{{ route(auth()->user()->isAdmin() ? 'admin.users.import-template' : 'pustakawan.users.import-template') }}"
                    class="inline-flex items-center gap-2 bg-purple-50 border border-purple-200 text-purple-700 px-4 py-2.5 rounded-lg text-sm font-medium hover:bg-purple-100 transition">
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"/></svg>
                    Download Template CSV
                </a>
                <div class="mt-4 p-3 bg-gray-50 rounded-lg">
                    <p class="text-xs font-medium text-gray-700 mb-1">Kolom CSV:</p>
                    <code class="text-xs text-gray-600">nisn, name, email, password</code>
                    <p class="text-xs text-gray-500 mt-2">* Wajib: <strong>nisn, name</strong></p>
                    <p class="text-xs text-gray-500">* Default: email <code>{nisn}@siswa.sch.id</code>, password <code>password</code></p>
                    <p class="text-xs text-gray-500">* NISN duplikat dilewati otomatis</p>
                </div>
            </div>

            <div class="bg-white rounded-xl shadow-sm p-6">
                <div class="flex items-center gap-3 mb-4">
                    <div class="w-10 h-10 bg-green-100 rounded-lg flex items-center justify-center">
                        <span class="text-green-600 text-lg font-bold">2</span>
                    </div>
                    <div>
                        <h3 class="font-semibold text-gray-900">Upload File</h3>
                        <p class="text-xs text-gray-500">Pilih file CSV yang sudah diisi</p>
                    </div>
                </div>
                <p class="text-sm text-gray-600 mb-4">Upload file CSV yang sudah kamu isi dengan data siswa.</p>
                <form action="{{ route(auth()->user()->isAdmin() ? 'admin.users.import.process' : 'pustakawan.users.import.process') }}" method="POST" enctype="multipart/form-data">
                    @csrf
                    <label class="block">
                        <input type="file" name="csv_file" accept=".csv,.txt" required
                            class="block w-full text-sm text-gray-500 file:mr-4 file:py-3 file:px-5 file:rounded-lg file:border-0 file:text-sm file:font-semibold file:bg-green-50 file:text-green-700 hover:file:bg-green-100 file:cursor-pointer cursor-pointer border border-gray-200 rounded-lg p-3">
                    </label>
                    @error('csv_file') <span class="text-red-500 text-xs mt-1 block">{{ $message }}</span> @enderror
                    <button type="submit"
                        class="mt-4 w-full bg-green-600 hover:bg-green-700 text-white px-4 py-2.5 rounded-lg text-sm font-medium transition">
                        Import Sekarang
                    </button>
                </form>
            </div>
        </div>
    @endif
</div>
</x-layouts.app>
