<?php

namespace App\Http\Controllers;

use App\Models\Category;
use Illuminate\Http\Request;

class CategoryController extends Controller
{
    public function store(Request $request)
    {
        $validated = $request->validate([
            'name' => 'required|string|max:255',
            'description' => 'nullable|string|max:500',
        ]);

        Category::create($validated);

        $route = auth()->user()->isAdmin() ? 'admin.categories.index' : 'pustakawan.categories.index';
        return redirect()->route($route)->with('success', 'Kategori berhasil ditambahkan.');
    }

    public function update(Request $request, string $id)
    {
        $category = Category::findOrFail($id);

        $validated = $request->validate([
            'name' => 'required|string|max:255',
            'description' => 'nullable|string|max:500',
        ]);

        $category->update($validated);

        $route = auth()->user()->isAdmin() ? 'admin.categories.index' : 'pustakawan.categories.index';
        return redirect()->route($route)->with('success', 'Kategori berhasil diperbarui.');
    }

    public function destroy(string $id)
    {
        Category::findOrFail($id)->delete();

        $route = auth()->user()->isAdmin() ? 'admin.categories.index' : 'pustakawan.categories.index';
        return redirect()->route($route)->with('success', 'Kategori berhasil dihapus.');
    }
}
