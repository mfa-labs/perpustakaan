<?php

namespace Tests\Feature;

use App\Livewire\PublicPage\BookDetail;
use App\Livewire\PublicPage\Katalog;
use App\Models\Book;
use App\Models\Category;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Livewire\Livewire;
use Tests\TestCase;

class PublicPageTest extends TestCase
{
    use RefreshDatabase;

    public function test_landing_page_renders(): void
    {
        $this->get('/')->assertStatus(200);
    }

    public function test_katalog_page_renders(): void
    {
        Livewire::test(Katalog::class)->assertStatus(200);
    }

    public function test_katalog_search_works(): void
    {
        $category = Category::create(['name' => 'Fiksi']);
        Book::create([
            'title' => 'Bumi', 'author' => 'Tere Liye', 'publisher' => 'Gramedia',
            'year' => 2014, 'isbn' => '978-602-03-0680-4', 'stock' => 3,
            'category_id' => $category->id, 'language' => 'Indonesia',
        ]);

        Livewire::test(Katalog::class)
            ->set('search', 'Bumi')
            ->assertSee('Bumi')
            ->assertDontSee('Tidak ada buku');
    }

    public function test_katalog_filter_by_category(): void
    {
        $cat1 = Category::create(['name' => 'Fiksi']);
        $cat2 = Category::create(['name' => 'Sains']);
        Book::create([
            'title' => 'Novel', 'author' => 'Author', 'publisher' => 'Pub',
            'year' => 2020, 'isbn' => '111', 'stock' => 1,
            'category_id' => $cat1->id, 'language' => 'Indonesia',
        ]);
        Book::create([
            'title' => 'Kamus Sains', 'author' => 'Author', 'publisher' => 'Pub',
            'year' => 2020, 'isbn' => '222', 'stock' => 1,
            'category_id' => $cat2->id, 'language' => 'Indonesia',
        ]);

        Livewire::test(Katalog::class)
            ->set('categoryId', $cat1->id)
            ->assertSee('Novel')
            ->assertDontSee('Kamus Sains');
    }

    public function test_book_detail_page_renders(): void
    {
        $category = Category::create(['name' => 'Fiksi']);
        $book = Book::create([
            'title' => 'Bumi', 'author' => 'Tere Liye', 'publisher' => 'Gramedia',
            'year' => 2014, 'isbn' => '978-602-03-0680-4', 'stock' => 3,
            'category_id' => $category->id, 'language' => 'Indonesia',
        ]);

        $this->get(route('public.book', $book->id))->assertStatus(200);
    }

    public function test_guest_book_form_page_renders(): void
    {
        $this->get('/hubungi-kami')->assertStatus(200);
    }

    public function test_visit_log_form_page_renders(): void
    {
        $this->get('/log-kunjungan')->assertStatus(200);
    }
}
