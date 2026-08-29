<div>
    <div class="max-w-3xl mx-auto px-4 py-8">
        <h1 class="text-3xl font-bold text-slate-900 mb-2">FAQ</h1>
        <p class="text-slate-600 mb-8">Pertanyaan yang sering ditanyakan tentang perpustakaan</p>

        @if(count($items) > 0)
            <div class="space-y-3" x-data="{ open: null }">
                @foreach($items as $index => $item)
                    <div class="bg-white rounded-xl shadow-sm overflow-hidden">
                        <button @click="open = open === {{ $index }} ? null : {{ $index }}"
                            class="w-full flex items-center justify-between px-6 py-4 text-left hover:bg-slate-50 transition">
                            <span class="font-medium text-slate-900 pr-4">{{ $item['question'] ?? '' }}</span>
                            <svg class="w-5 h-5 text-slate-400 flex-shrink-0 transition-transform duration-200"
                                :class="open === {{ $index }} ? 'rotate-180' : ''"
                                fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/>
                            </svg>
                        </button>
                        <div x-show="open === {{ $index }}" x-collapse x-cloak
                            class="px-6 pb-4 text-slate-600 leading-relaxed border-t border-slate-100">
                            <p class="pt-3">{{ $item['answer'] ?? '' }}</p>
                        </div>
                    </div>
                @endforeach
            </div>
        @else
            <div class="bg-white rounded-xl shadow-sm p-12 text-center text-slate-500">
                FAQ belum tersedia.
            </div>
        @endif
    </div>
</div>
