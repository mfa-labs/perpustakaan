@props(['title', 'value', 'description' => '', 'color' => 'blue'])

<div class="bg-white p-4 rounded-lg shadow">
    <h3 class="text-gray-500 text-sm">{{ $title }}</h3>
    <p class="text-2xl font-bold text-{{ $color }}-600">{{ $value }}</p>
    @if($description)
        <p class="text-xs text-gray-400 mt-1">{{ $description }}</p>
    @endif
</div>
