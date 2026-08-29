<?php

namespace App\Http\Controllers;

use App\Models\Book;
use App\Models\Category;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Storage;

class BookController extends Controller
{
    public function store(Request $request)
    {
        $validated = $request->validate([
            'title' => 'required|string|max:255',
            'author' => 'required|string|max:255',
            'publisher' => 'required|string|max:255',
            'year' => 'required|digits:4|integer|min:1900|max:2030',
            'isbn' => 'required|string|max:255',
            'edition' => 'nullable|string|max:255',
            'language' => 'required|string|max:255',
            'page_count' => 'nullable|integer|min:1',
            'synopsis' => 'nullable|string',
            'stock' => 'required|integer|min:0',
            'categoryId' => 'required|exists:categories,id',
            'coverImage' => 'nullable|image|max:2048',
        ]);

        $data = [
            'title' => $validated['title'],
            'author' => $validated['author'],
            'publisher' => $validated['publisher'],
            'year' => (int) $validated['year'],
            'isbn' => $validated['isbn'],
            'edition' => $validated['edition'] ?? null,
            'language' => $validated['language'],
            'page_count' => $validated['page_count'] ?? null,
            'synopsis' => $validated['synopsis'] ?? null,
            'stock' => $validated['stock'],
            'category_id' => $validated['categoryId'],
        ];

        if ($request->hasFile('coverImage')) {
            $data['cover_image'] = $request->file('coverImage')->store('covers', 'public');
        }

        Book::create($data);

        $route = auth()->user()->isAdmin() ? 'admin.books.index' : 'pustakawan.books.index';
        return redirect()->route($route)->with('success', 'Buku berhasil ditambahkan.');
    }

    public function update(Request $request, string $id)
    {
        $book = Book::findOrFail($id);

        $validated = $request->validate([
            'title' => 'required|string|max:255',
            'author' => 'required|string|max:255',
            'publisher' => 'required|string|max:255',
            'year' => 'required|digits:4|integer|min:1900|max:2030',
            'isbn' => 'required|string|max:255',
            'edition' => 'nullable|string|max:255',
            'language' => 'required|string|max:255',
            'page_count' => 'nullable|integer|min:1',
            'synopsis' => 'nullable|string',
            'stock' => 'required|integer|min:0',
            'categoryId' => 'required|exists:categories,id',
            'coverImage' => 'nullable|image|max:2048',
        ]);

        $data = [
            'title' => $validated['title'],
            'author' => $validated['author'],
            'publisher' => $validated['publisher'],
            'year' => (int) $validated['year'],
            'isbn' => $validated['isbn'],
            'edition' => $validated['edition'] ?? null,
            'language' => $validated['language'],
            'page_count' => $validated['page_count'] ?? null,
            'synopsis' => $validated['synopsis'] ?? null,
            'stock' => $validated['stock'],
            'category_id' => $validated['categoryId'],
        ];

        if ($request->hasFile('coverImage')) {
            if ($book->cover_image) {
                Storage::disk('public')->delete($book->cover_image);
            }
            $data['cover_image'] = $request->file('coverImage')->store('covers', 'public');
        }

        $book->update($data);

        $route = auth()->user()->isAdmin() ? 'admin.books.index' : 'pustakawan.books.index';
        return redirect()->route($route)->with('success', 'Buku berhasil diperbarui.');
    }
}
