@props([
    'name' => '',
    'options' => [],
    'value' => '',
    'placeholder' => '-- Pilih --',
    'label' => '',
    'searchPlaceholder' => 'Ketik untuk mencari...',
])

@php
    $optionsJson = json_encode($options);
    $escapedOptions = '{!! $optionsJson !!}';
@endphp

<div x-data="searchSelect('{{ $name }}', @js($options), @js($value))" @click.outside="open = false" class="relative">

    @if($label)
        <label class="block text-sm font-medium text-gray-700 mb-1">{{ $label }}</label>
    @endif

    <button type="button" @click="open = !open"
        class="w-full px-4 py-2.5 border border-gray-300 rounded-lg bg-white text-left text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 flex items-center justify-between">
        <span :class="selectedLabel ? 'text-gray-900' : 'text-gray-400'" x-text="selectedLabel || '{{ $placeholder }}'"></span>
        <svg class="w-4 h-4 text-gray-400 transition-transform shrink-0 ml-2" :class="open ? 'rotate-180' : ''" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/>
        </svg>
    </button>

    <div x-show="open" x-cloak x-transition:enter="transition ease-out duration-100" x-transition:enter-start="opacity-0 scale-95"
        x-transition:enter-end="opacity-100 scale-100" x-transition:leave="transition ease-in duration-75"
        x-transition:leave-start="opacity-100 scale-100" x-transition:leave-end="opacity-0 scale-95"
        class="absolute z-50 mt-1 w-full bg-white border border-gray-200 rounded-xl shadow-xl overflow-hidden">

        <div class="p-2 border-b border-gray-100">
            <input type="text" x-model="search" placeholder="{{ $searchPlaceholder }}" @click.stop
                class="w-full px-3 py-2 border border-gray-200 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500">
        </div>

        <div class="max-h-60 overflow-y-auto p-1">
            <button type="button" @click="select('')"
                class="w-full text-left px-3 py-2 text-sm rounded-lg hover:bg-blue-50 text-gray-500"
                x-show="!search && selected != ''">
                {{ $placeholder }}
            </button>
            <template x-for="opt in filtered" :key="opt.value">
                <button type="button" @click="select(opt.value)"
                    class="w-full text-left px-3 py-2 text-sm rounded-lg hover:bg-blue-50 flex items-center justify-between"
                    :class="selected == opt.value ? 'bg-blue-50 text-blue-700 font-medium' : 'text-gray-700'">
                    <span x-text="opt.label"></span>
                    <svg x-show="selected == opt.value" class="w-4 h-4 text-blue-600 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"/>
                    </svg>
                </button>
            </template>
            <div x-show="filtered.length === 0" class="px-3 py-4 text-center text-sm text-gray-400">
                Tidak ditemukan
            </div>
        </div>
    </div>
</div>
