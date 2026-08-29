<div>
    <div class="flex justify-between items-center mb-6">
        <div>
            <h1 class="text-2xl font-bold">Laporan Kunjungan</h1>
            <p class="text-gray-500 text-sm mt-1">Statistik kunjungan perpustakaan</p>
        </div>
        <a href="{{ route(auth()->user()->isAdmin() ? 'admin.reports.visit.export' : 'pustakawan.reports.visit.export', ['date_from' => $dateFrom, 'date_to' => $dateTo]) }}"
            class="inline-flex items-center gap-2 bg-green-600 hover:bg-green-700 text-white px-4 py-2 rounded-lg text-sm font-medium">
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"/></svg>
            Export CSV
        </a>
    </div>

    <!-- Filter -->
    <div class="bg-white rounded-xl shadow-sm p-4 mb-6">
        <form method="GET" class="flex flex-wrap items-end gap-4">
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Dari</label>
                <input type="date" name="date_from" value="{{ $dateFrom }}" class="px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500">
            </div>
            <div>
                <label class="block text-sm font-medium text-gray-700 mb-1">Sampai</label>
                <input type="date" name="date_to" value="{{ $dateTo }}" class="px-3 py-2 border border-gray-300 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500">
            </div>
            <button type="submit" class="px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg text-sm font-medium transition">
                Filter
            </button>
        </form>
    </div>

    <!-- Summary Cards -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
        <div class="bg-white rounded-xl shadow-sm p-5">
            <div class="flex items-center gap-4">
                <div class="w-12 h-12 bg-blue-100 rounded-xl flex items-center justify-center">
                    <svg class="w-6 h-6 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 16l-4-4m0 0l4-4m-4 4h14m-5 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h7a3 3 0 013 3v1"/></svg>
                </div>
                <div>
                    <div class="text-2xl font-bold text-gray-900">{{ $totalCheckIn }}</div>
                    <div class="text-sm text-gray-500">Total Check-In</div>
                </div>
            </div>
        </div>
        <div class="bg-white rounded-xl shadow-sm p-5">
            <div class="flex items-center gap-4">
                <div class="w-12 h-12 bg-green-100 rounded-xl flex items-center justify-center">
                    <svg class="w-6 h-6 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"/></svg>
                </div>
                <div>
                    <div class="text-2xl font-bold text-gray-900">{{ $totalCheckOut }}</div>
                    <div class="text-sm text-gray-500">Total Check-Out</div>
                </div>
            </div>
        </div>
        <div class="bg-white rounded-xl shadow-sm p-5">
            <div class="flex items-center gap-4">
                <div class="w-12 h-12 bg-amber-100 rounded-xl flex items-center justify-center">
                    <svg class="w-6 h-6 text-amber-600" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
                </div>
                <div>
                    <div class="text-2xl font-bold text-gray-900">{{ number_format($avgDuration, 0) }}</div>
                    <div class="text-sm text-gray-500">Rata-rata Durasi (menit)</div>
                </div>
            </div>
        </div>
    </div>

    <!-- Chart -->
    <div class="bg-white rounded-xl shadow-sm p-6 mb-6">
        <h2 class="font-semibold text-gray-900 mb-4">Grafik Kunjungan</h2>
        @php
            $allVals = array_merge($chartData['check_in'], $chartData['check_out']);
            $maxVal = max($allVals) ?: 1;
            $chartWidth = 700;
            $chartHeight = 200;
            $padding = 40;
            $pointCount = count($chartData['labels']);
            $stepX = $pointCount > 1 ? ($chartWidth - 2 * $padding) / ($pointCount - 1) : 0;
        @endphp
        <div class="overflow-x-auto">
            <svg viewBox="0 0 {{ $chartWidth }} {{ $chartHeight + 50 }}" class="w-full min-w-[500px]" xmlns="http://www.w3.org/2000/svg">
                <!-- Grid lines -->
                @for($i = 0; $i <= 4; $i++)
                    @php $y = $chartHeight - ($i / 4 * $chartHeight) + 10; @endphp
                    <line x1="{{ $padding }}" y1="{{ $y }}" x2="{{ $chartWidth - $padding }}" y2="{{ $y }}" stroke="#e5e7eb" stroke-width="1" stroke-dasharray="4"/>
                    <text x="{{ $padding - 8 }}" y="{{ $y + 4 }}" text-anchor="end" fill="#9ca3af" font-size="10">{{ round($maxVal * $i / 4) }}</text>
                @endfor

                <!-- X-axis labels -->
                @foreach($chartData['labels'] as $i => $label)
                    @php $x = $padding + $i * $stepX; @endphp
                    <text x="{{ $x }}" y="{{ $chartHeight + 35 }}" text-anchor="middle" fill="#9ca3af" font-size="9">{{ \Carbon\Carbon::parse(explode(', ', $label)[1])->format('d/m') }}</text>
                @endforeach

                <!-- Area fill - Check-In -->
                @if($pointCount > 1)
                    <polygon
                        points="@foreach($chartData['check_in'] as $i => $val){{ $padding + $i * $stepX }},{{ $chartHeight - ($val / $maxVal * $chartHeight) + 10 }} @endforeach{{ $padding + ($pointCount - 1) * $stepX }},{{ $chartHeight + 10 }} {{ $padding }},{{ $chartHeight + 10 }}"
                        fill="url(#checkInGradient)" opacity="0.3"/>

                    <!-- Line - Check-Out -->
                    <polyline
                        points="@foreach($chartData['check_out'] as $i => $val){{ $padding + $i * $stepX }},{{ $chartHeight - ($val / $maxVal * $chartHeight) + 10 }} @endforeach"
                        fill="none" stroke="#10b981" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>

                    <!-- Line - Check-In -->
                    <polyline
                        points="@foreach($chartData['check_in'] as $i => $val){{ $padding + $i * $stepX }},{{ $chartHeight - ($val / $maxVal * $chartHeight) + 10 }} @endforeach"
                        fill="none" stroke="#3b82f6" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>
                @endif

                <!-- Dots - Check-In -->
                @foreach($chartData['check_in'] as $i => $val)
                    @php $x = $padding + $i * $stepX; $y = $chartHeight - ($val / $maxVal * $chartHeight) + 10; @endphp
                    <circle cx="{{ $x }}" cy="{{ $y }}" r="4" fill="#3b82f6" stroke="white" stroke-width="2"/>
                    @if($val > 0)
                        <text x="{{ $x }}" y="{{ $y - 10 }}" text-anchor="middle" fill="#3b82f6" font-size="10" font-weight="600">{{ $val }}</text>
                    @endif
                @endforeach

                <!-- Dots - Check-Out -->
                @foreach($chartData['check_out'] as $i => $val)
                    @php $x = $padding + $i * $stepX; $y = $chartHeight - ($val / $maxVal * $chartHeight) + 10; @endphp
                    <circle cx="{{ $x }}" cy="{{ $y }}" r="4" fill="#10b981" stroke="white" stroke-width="2"/>
                @endforeach

                <!-- Gradient definitions -->
                <defs>
                    <linearGradient id="checkInGradient" x1="0%" y1="0%" x2="0%" y2="100%">
                        <stop offset="0%" stop-color="#3b82f6"/>
                        <stop offset="100%" stop-color="#3b82f6" stop-opacity="0"/>
                    </linearGradient>
                </defs>
            </svg>
        </div>
        <div class="flex items-center justify-center gap-6 mt-4 text-sm text-gray-500">
            <span class="flex items-center gap-2"><span class="w-3 h-3 bg-blue-500 rounded-full"></span> Check-In</span>
            <span class="flex items-center gap-2"><span class="w-3 h-3 bg-emerald-500 rounded-full"></span> Check-Out</span>
        </div>
    </div>

    <!-- Table -->
    <div class="bg-white rounded-xl shadow-sm overflow-hidden">
        <div class="p-4 border-b border-gray-100">
            <h2 class="font-semibold text-gray-900">Detail Harian</h2>
        </div>
        <div class="overflow-x-auto">
            <table class="w-full text-sm">
                <thead class="bg-gray-50">
                    <tr>
                        <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Tanggal</th>
                        <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">Hari</th>
                        <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Check-In</th>
                        <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Check-Out</th>
                        <th class="px-4 py-3 text-center text-xs font-medium text-gray-500 uppercase">Rata-rata Durasi</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-gray-100">
                    @forelse($data as $row)
                        <tr class="hover:bg-gray-50">
                            <td class="px-4 py-3 text-gray-900 font-medium">{{ $row['date'] }}</td>
                            <td class="px-4 py-3 text-gray-500">{{ $row['day'] }}</td>
                            <td class="px-4 py-3 text-center">
                                <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-blue-100 text-blue-700 text-sm font-medium">{{ $row['check_in'] }}</span>
                            </td>
                            <td class="px-4 py-3 text-center">
                                <span class="inline-flex items-center justify-center w-8 h-8 rounded-full bg-green-100 text-green-700 text-sm font-medium">{{ $row['check_out'] }}</span>
                            </td>
                            <td class="px-4 py-3 text-center text-gray-600">
                                {{ $row['avg_duration'] > 0 ? $row['avg_duration'] . ' menit' : '-' }}
                            </td>
                        </tr>
                    @empty
                        <tr>
                            <td colspan="5" class="px-4 py-8 text-center text-gray-400">Tidak ada data kunjungan</td>
                        </tr>
                    @endforelse
                </tbody>
                <tfoot class="bg-gray-50 font-medium">
                    <tr>
                        <td colspan="2" class="px-4 py-3 text-gray-900">Total</td>
                        <td class="px-4 py-3 text-center text-blue-700">{{ $totalCheckIn }}</td>
                        <td class="px-4 py-3 text-center text-green-700">{{ $totalCheckOut }}</td>
                        <td class="px-4 py-3 text-center text-gray-600">{{ number_format($avgDuration, 0) }} menit</td>
                    </tr>
                </tfoot>
            </table>
        </div>
    </div>
</div>
