<div>
    <div class="max-w-4xl mx-auto px-4 py-8">
        <a href="{{ route('public.announcements') }}" class="text-blue-600 hover:underline text-sm mb-4 inline-block">&larr; Kembali ke Pengumuman</a>

        <div class="bg-white rounded-xl shadow-sm p-8">
            <h1 class="text-3xl font-bold text-gray-900 mb-2">{{ $announcement->title }}</h1>
            <p class="text-sm text-gray-500 mb-6">Diterbitkan {{ $announcement->published_at?->format('d M Y') }}</p>

            <div class="prose prose-gray max-w-none">
                {!! \Illuminate\Support\Str::markdown($announcement->content) !!}
            </div>
        </div>
    </div>
</div>
