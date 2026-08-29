<?php

namespace Tests\Feature;

use App\Livewire\Report\ReportFine;
use App\Livewire\Report\ReportInventory;
use App\Livewire\Report\ReportLoan;
use App\Livewire\Report\ReportReturn;
use App\Models\Book;
use App\Models\Category;
use App\Models\Fine;
use App\Models\Loan;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Livewire\Livewire;
use Tests\TestCase;

class ReportTest extends TestCase
{
    use RefreshDatabase;

    private function createAdmin(): User
    {
        return User::factory()->create(['role' => 'admin']);
    }

    public function test_admin_can_view_loan_report(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(ReportLoan::class)->assertStatus(200);
    }

    public function test_admin_can_view_return_report(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(ReportReturn::class)->assertStatus(200);
    }

    public function test_admin_can_view_fine_report(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(ReportFine::class)->assertStatus(200);
    }

    public function test_admin_can_view_inventory_report(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(ReportInventory::class)->assertStatus(200);
    }

    public function test_loan_report_shows_active_loans(): void
    {
        $this->actingAs($this->createAdmin());
        $siswa = User::factory()->create(['role' => 'siswa']);
        $category = Category::create(['name' => 'Fiksi']);
        $book = Book::create([
            'title' => 'Bumi', 'author' => 'Tere', 'publisher' => 'Gramedia',
            'year' => 2014, 'isbn' => '111', 'stock' => 3,
            'category_id' => $category->id, 'language' => 'Indonesia',
        ]);
        Loan::create([
            'user_id' => $siswa->id, 'book_id' => $book->id,
            'loan_date' => now(), 'due_date' => now()->addDays(7),
            'status' => 'active',
        ]);

        Livewire::test(ReportLoan::class)
            ->assertSee('Bumi')
            ->assertSee('1');
    }

    public function test_inventory_report_shows_books(): void
    {
        $this->actingAs($this->createAdmin());
        $category = Category::create(['name' => 'Fiksi']);
        Book::create([
            'title' => 'Bumi', 'author' => 'Tere', 'publisher' => 'Gramedia',
            'year' => 2014, 'isbn' => '111', 'stock' => 3,
            'category_id' => $category->id, 'language' => 'Indonesia',
        ]);

        Livewire::test(ReportInventory::class)
            ->assertSee('Bumi')
            ->assertSee('3');
    }
}
