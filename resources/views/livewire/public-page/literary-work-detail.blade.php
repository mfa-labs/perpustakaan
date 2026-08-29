<div>
    <div class="max-w-3xl mx-auto px-4 py-8">
        <a href="{{ route('public.literary-works') }}" class="text-purple-600 hover:underline text-sm mb-4 inline-block">&larr; Kembali ke Pojok Literasi</a>

        <article class="bg-white rounded-lg shadow p-8">
            <span class="text-xs px-3 py-1 rounded bg-purple-100 text-purple-800">{{ ucfirst($work->category) }}</span>
            <h1 class="text-3xl font-bold text-gray-900 mt-3 mb-2">{{ $work->title }}</h1>
            <p class="text-gray-600 mb-1">{{ $work->author_name }} {{ $work->author_class ? "— {$work->author_class}" : '' }}</p>
            <p class="text-sm text-gray-400 mb-6">Diterbitkan {{ $work->published_at?->format('d M Y') }}</p>

            <div class="prose prose-purple max-w-none">
                {!! nl2br(e($work->content)) !!}
            </div>
        </article>
    </div>
</div>
