<?php

namespace Tests\Feature;

use App\Livewire\Book\BookForm;
use App\Livewire\Book\BookList;
use App\Livewire\Category\CategoryList;
use App\Models\Book;
use App\Models\Category;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Livewire\Livewire;
use Tests\TestCase;

class BookCrudTest extends TestCase
{
    use RefreshDatabase;

    private function createAdmin(): User
    {
        return User::factory()->create(['role' => 'admin']);
    }

    private function createPustakawan(): User
    {
        return User::factory()->create(['role' => 'pustakawan']);
    }

    public function test_admin_can_view_book_list(): void
    {
        $this->actingAs($this->createAdmin());

        Livewire::test(BookList::class)->assertStatus(200);
    }

    public function test_pustakawan_can_view_book_list(): void
    {
        $this->actingAs($this->createPustakawan());

        Livewire::test(BookList::class)->assertStatus(200);
    }

    public function test_admin_can_create_book(): void
    {
        $this->actingAs($this->createAdmin());
        $category = Category::create(['name' => 'Fiksi']);

        $this->post(route('admin.books.store'), [
            'title' => 'Bumi',
            'author' => 'Tere Liye',
            'publisher' => 'Gramedia',
            'year' => '2014',
            'isbn' => '978-602-03-1234-5',
            'categoryId' => $category->id,
            'stock' => 3,
            'language' => 'Indonesia',
        ])->assertRedirect(route('admin.books.index'));

        $this->assertDatabaseHas('books', [
            'title' => 'Bumi',
            'author' => 'Tere Liye',
        ]);
    }

    public function test_admin_can_edit_book(): void
    {
        $this->actingAs($this->createAdmin());
        $category = Category::create(['name' => 'Fiksi']);
        $book = Book::create([
            'title' => 'Bumi',
            'author' => 'Tere Liye',
            'publisher' => 'Gramedia',
            'year' => 2014,
            'isbn' => '978-602-03-1234-5',
            'category_id' => $category->id,
            'stock' => 3,
            'language' => 'Indonesia',
        ]);

        $this->put(route('admin.books.update', $book->id), [
            'title' => 'Bulan',
            'author' => 'Tere Liye',
            'publisher' => 'Gramedia',
            'year' => '2014',
            'isbn' => '978-602-03-1234-5',
            'categoryId' => $category->id,
            'stock' => 3,
            'language' => 'Indonesia',
        ])->assertRedirect(route('admin.books.index'));

        $this->assertDatabaseHas('books', [
            'id' => $book->id,
            'title' => 'Bulan',
        ]);
    }

    public function test_admin_can_delete_book(): void
    {
        $this->actingAs($this->createAdmin());
        $category = Category::create(['name' => 'Fiksi']);
        $book = Book::create([
            'title' => 'Bumi',
            'author' => 'Tere Liye',
            'publisher' => 'Gramedia',
            'year' => 2014,
            'isbn' => '978-602-03-1234-5',
            'category_id' => $category->id,
            'stock' => 3,
            'language' => 'Indonesia',
        ]);

        Livewire::test(BookList::class)
            ->call('confirmDelete', $book->id)
            ->assertSet('showDeleteModal', true)
            ->call('delete')
            ->assertSet('showDeleteModal', false);

        $this->assertDatabaseMissing('books', ['id' => $book->id]);
    }

    public function test_search_filters_books(): void
    {
        $this->actingAs($this->createAdmin());
        $category = Category::create(['name' => 'Fiksi']);
        Book::create([
            'title' => 'Bumi', 'author' => 'Tere Liye', 'publisher' => 'Gramedia',
            'year' => 2014, 'isbn' => '111', 'category_id' => $category->id, 'stock' => 3, 'language' => 'Indonesia',
        ]);
        Book::create([
            'title' => 'Laskar Pelangi', 'author' => 'Andrea Hirata', 'publisher' => 'Bentang',
            'year' => 2005, 'isbn' => '222', 'category_id' => $category->id, 'stock' => 2, 'language' => 'Indonesia',
        ]);

        Livewire::test(BookList::class)
            ->set('search', 'Bumi')
            ->assertSee('Bumi')
            ->assertDontSee('Laskar Pelangi');
    }
}
