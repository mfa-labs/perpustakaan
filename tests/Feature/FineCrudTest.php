<?php

namespace Tests\Feature;

use App\Livewire\Fine\FineList;
use App\Livewire\Fine\FineProcess;
use App\Models\Book;
use App\Models\Category;
use App\Models\Fine;
use App\Models\Loan;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Livewire\Livewire;
use Tests\TestCase;

class FineCrudTest extends TestCase
{
    use RefreshDatabase;

    private function createAdmin(): User
    {
        return User::factory()->create(['role' => 'admin']);
    }

    private function createSiswa(): User
    {
        return User::factory()->create(['role' => 'siswa', 'nisn' => '0081234099']);
    }

    private function createBook(): Book
    {
        $category = Category::create(['name' => 'Fiksi']);
        return Book::create([
            'title' => 'Bumi', 'author' => 'Tere Liye', 'publisher' => 'Gramedia',
            'year' => 2014, 'isbn' => '978-602-03-0680-4', 'stock' => 3,
            'category_id' => $category->id, 'language' => 'Indonesia',
        ]);
    }

    public function test_admin_can_view_fine_list(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(FineList::class)->assertStatus(200);
    }

    public function test_fine_list_shows_unpaid_total(): void
    {
        $this->actingAs($this->createAdmin());
        $siswa = $this->createSiswa();
        $book = $this->createBook();
        $loan = Loan::create([
            'user_id' => $siswa->id, 'book_id' => $book->id,
            'loan_date' => now()->subDays(10), 'due_date' => now()->subDays(3),
            'return_date' => now(), 'status' => 'returned',
        ]);
        Fine::create(['loan_id' => $loan->id, 'user_id' => $siswa->id, 'amount' => 1500, 'paid' => false]);

        Livewire::test(FineList::class)
            ->assertSee('1.500');
    }

    public function test_admin_can_search_fines(): void
    {
        $this->actingAs($this->createAdmin());
        $siswa = $this->createSiswa();
        $book = $this->createBook();
        $loan = Loan::create([
            'user_id' => $siswa->id, 'book_id' => $book->id,
            'loan_date' => now()->subDays(10), 'due_date' => now()->subDays(3),
            'return_date' => now(), 'status' => 'returned',
        ]);
        Fine::create(['loan_id' => $loan->id, 'user_id' => $siswa->id, 'amount' => 1500, 'paid' => false]);

        Livewire::test(FineList::class)
            ->set('search', $siswa->name)
            ->assertSee($siswa->name);
    }

    public function test_admin_can_process_fine_payment(): void
    {
        $this->actingAs($this->createAdmin());
        $siswa = $this->createSiswa();
        $book = $this->createBook();
        $loan = Loan::create([
            'user_id' => $siswa->id, 'book_id' => $book->id,
            'loan_date' => now()->subDays(10), 'due_date' => now()->subDays(3),
            'return_date' => now(), 'status' => 'returned',
        ]);
        $fine = Fine::create(['loan_id' => $loan->id, 'user_id' => $siswa->id, 'amount' => 1500, 'paid' => false]);

        Livewire::test(FineProcess::class)
            ->set('fineId', (string) $fine->id)
            ->call('searchFine')
            ->assertSet('fine.id', $fine->id)
            ->call('confirmPay')
            ->assertSet('showConfirmModal', true)
            ->call('processPay')
            ->assertRedirect();

        $this->assertDatabaseHas('fines', ['id' => $fine->id, 'paid' => true]);
    }
}
