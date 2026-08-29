<div>
    <div class="mb-6">
        <h1 class="text-2xl font-bold">Import Data Siswa</h1>
        <p class="text-gray-500 text-sm mt-1">Upload file CSV untuk menambah siswa secara massal</p>
    </div>

    @if($done)
        <!-- STEP 4: Hasil -->
        <div class="rounded-xl p-6 {{ $imported ? 'bg-green-50 border border-green-200' : 'bg-red-50 border border-red-200' }}">
            <div class="flex items-center gap-3 mb-3">
                <span class="text-3xl">{{ $imported ? '✅' : '❌' }}</span>
                <div>
                    <h3 class="font-semibold {{ $imported ? 'text-green-900' : 'text-red-900' }}">
                        {{ $imported ? 'Import Selesai!' : 'Import Gagal' }}
                    </h3>
                    <p class="text-sm {{ $imported ? 'text-green-700' : 'text-red-700' }}">
                        Berhasil: {{ $successCount }} dari {{ $totalRows }} baris.
                    </p>
                </div>
            </div>
            @if(count($errors) > 0)
                <div class="mt-3 bg-white rounded-lg p-4 border {{ $imported ? 'border-green-200' : 'border-red-200' }}">
                    <p class="text-sm font-medium text-gray-700 mb-2">Detail Error:</p>
                    <ul class="list-disc list-inside text-sm text-red-600 space-y-0.5 max-h-40 overflow-y-auto">
                        @foreach($errors as $err)
                            <li>{{ $err }}</li>
                        @endforeach
                    </ul>
                </div>
            @endif
            <div class="flex gap-3 mt-4">
                <button wire:click="resetImport"
                    class="text-sm font-medium text-purple-600 hover:text-purple-800">
                    ← Import Lagi
                </button>
                <a href="{{ route(auth()->user()->isAdmin() ? 'admin.users.index' : 'pustakawan.users.index') }}"
                    class="text-sm font-medium text-gray-600 hover:text-gray-800">
                    Lihat Daftar Siswa →
                </a>
            </div>
        </div>

    @elseif(count($preview) > 0)
        <!-- STEP 3: Preview -->
        <div class="bg-white rounded-xl shadow-sm p-6 mb-6">
            <div class="flex items-center justify-between mb-4">
                <div>
                    <h3 class="font-semibold text-gray-900">Preview Data</h3>
                    <p class="text-sm text-gray-500">{{ $totalRows }} baris ditemukan</p>
                </div>
                <div class="flex gap-2">
                    <button wire:click="resetImport"
                        class="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg text-sm font-medium hover:bg-gray-50">
                        Batal
                    </button>
                    <button wire:click="import" wire:loading.attr="disabled"
                        class="bg-purple-600 hover:bg-purple-700 text-white px-4 py-2 rounded-lg text-sm font-medium disabled:opacity-50">
                        <span wire:loading.remove wire:target="import">Import Semua</span>
                        <span wire:loading wire:target="import">Mengimport...</span>
                    </button>
                </div>
            </div>
            <div class="overflow-x-auto border rounded-lg">
                <table class="w-full text-sm">
                    <thead class="bg-gray-50">
                        <tr>
                            @foreach(array_keys($preview[0]) as $col)
                                <th class="px-3 py-2 text-left text-xs font-medium text-gray-500 uppercase">{{ $col }}</th>
                            @endforeach
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100">
                        @foreach($preview as $row)
                            <tr class="hover:bg-gray-50">
                                @foreach($row as $val)
                                    <td class="px-3 py-2 text-gray-700">{{ $val }}</td>
                                @endforeach
                            </tr>
                        @endforeach
                    </tbody>
                </table>
            </div>
            @if($totalRows > 10)
                <p class="text-xs text-gray-400 mt-2">Menampilkan 10 dari {{ $totalRows }} baris</p>
            @endif
        </div>

    @else
        <!-- STEP 1 & 2: Download Template + Upload -->
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <!-- Step 1: Download Template -->
            <div class="bg-white rounded-xl shadow-sm p-6">
                <div class="flex items-center gap-3 mb-4">
                    <div class="w-10 h-10 bg-purple-100 rounded-lg flex items-center justify-center">
                        <span class="text-purple-600 text-lg">1</span>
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

            <!-- Step 2: Upload File -->
            <div class="bg-white rounded-xl shadow-sm p-6">
                <div class="flex items-center gap-3 mb-4">
                    <div class="w-10 h-10 bg-green-100 rounded-lg flex items-center justify-center">
                        <span class="text-green-600 text-lg">2</span>
                    </div>
                    <div>
                        <h3 class="font-semibold text-gray-900">Upload File</h3>
                        <p class="text-xs text-gray-500">Pilih file CSV yang sudah diisi</p>
                    </div>
                </div>
                <p class="text-sm text-gray-600 mb-4">Upload file CSV yang sudah kamu isi dengan data siswa.</p>
                <label class="block">
                    <input type="file" wire:model="csvFile" accept=".csv,.txt"
                        class="block w-full text-sm text-gray-500 file:mr-4 file:py-3 file:px-5 file:rounded-lg file:border-0 file:text-sm file:font-semibold file:bg-green-50 file:text-green-700 hover:file:bg-green-100 file:cursor-pointer cursor-pointer border border-gray-200 rounded-lg p-3">
                </label>
                @error('csvFile') <span class="text-red-500 text-xs mt-1 block">{{ $message }}</span> @enderror
                @if($csvFile)
                    <div class="mt-3 flex items-center gap-2 text-sm text-green-700">
                        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"/></svg>
                        File dipilih — preview akan muncul di bawah
                    </div>
                @endif
            </div>
        </div>
    @endif
</div>
