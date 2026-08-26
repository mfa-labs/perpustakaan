<?php

namespace Tests\Feature;

use App\Livewire\Loan\LoanHistory;
use App\Livewire\Loan\LoanList;
use App\Livewire\Loan\LoanProcess;
use App\Livewire\Loan\LoanReturn;
use App\Models\Book;
use App\Models\Category;
use App\Models\Loan;
use App\Models\Setting;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Livewire\Livewire;
use Tests\TestCase;

class LoanCrudTest extends TestCase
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

    private function seedSettings(): void
    {
        Setting::create(['key' => 'max_borrow', 'value' => '3']);
        Setting::create(['key' => 'loan_days', 'value' => '7']);
        Setting::create(['key' => 'fine_per_day', 'value' => '500']);
        Setting::create(['key' => 'max_extension', 'value' => '1']);
    }

    public function test_admin_can_view_loan_list(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(LoanList::class)->assertStatus(200);
    }

    public function test_admin_can_process_loan(): void
    {
        $this->seedSettings();
        $this->actingAs($this->createAdmin());
        $siswa = $this->createSiswa();
        $book = $this->createBook();

        Livewire::test(LoanProcess::class)
            ->set('searchNisn', '0081234099')
            ->assertSet('siswa.id', $siswa->id)
            ->set('bookId', $book->id)
            ->call('processLoan')
            ->assertRedirect();

        $this->assertDatabaseHas('loans', [
            'user_id' => $siswa->id,
            'book_id' => $book->id,
            'status' => 'active',
        ]);
    }

    public function test_cannot_borrow_more_than_max(): void
    {
        $this->seedSettings();
        $this->actingAs($this->createAdmin());
        $siswa = $this->createSiswa();
        $category = Category::create(['name' => 'Fiksi']);

        for ($i = 0; $i < 3; $i++) {
            $book = Book::create([
                "title" => "Book $i", "author" => "Author", "publisher" => "Pub",
                "year" => 2020, "isbn" => "isbn-$i", "stock" => 1,
                "category_id" => $category->id, "language" => "Indonesia",
            ]);
            Loan::create([
                'user_id' => $siswa->id, 'book_id' => $book->id,
                'loan_date' => now(), 'due_date' => now()->addDays(7),
                'status' => 'active',
            ]);
        }

        $newBook = Book::create([
            'title' => 'Book 4', 'author' => 'Author', 'publisher' => 'Pub',
            'year' => 2020, 'isbn' => 'isbn-4', 'stock' => 1,
            'category_id' => $category->id, 'language' => 'Indonesia',
        ]);

        Livewire::test(LoanProcess::class)
            ->set('searchNisn', '0081234099')
            ->set('bookId', $newBook->id)
            ->call('processLoan')
            ->assertSee('maksimal');
    }

    public function test_admin_can_return_book(): void
    {
        $this->seedSettings();
        $admin = $this->createAdmin();
        $this->actingAs($admin);
        $siswa = $this->createSiswa();
        $book = $this->createBook();

        $loan = Loan::create([
            'user_id' => $siswa->id, 'book_id' => $book->id,
            'loan_date' => now()->subDays(5), 'due_date' => now()->addDays(2),
            'status' => 'active',
        ]);

        Livewire::test(LoanReturn::class)
            ->set('loanId', (string) $loan->id)
            ->call('searchLoan')
            ->assertSet('selectedLoan.id', $loan->id)
            ->call('confirmReturn')
            ->assertSet('showConfirmModal', true)
            ->call('processReturn')
            ->assertRedirect();

        $this->assertDatabaseHas('loans', ['id' => $loan->id, 'status' => 'returned']);
    }

    public function test_overdue_book_gets_fine(): void
    {
        $this->seedSettings();
        $admin = $this->createAdmin();
        $this->actingAs($admin);
        $siswa = $this->createSiswa();
        $book = $this->createBook();

        $loan = Loan::create([
            'user_id' => $siswa->id, 'book_id' => $book->id,
            'loan_date' => now()->subDays(10), 'due_date' => now()->subDays(3),
            'status' => 'active',
        ]);

        Livewire::test(LoanReturn::class)
            ->set('loanId', (string) $loan->id)
            ->call('searchLoan')
            ->call('processReturn')
            ->assertRedirect();

        $this->assertDatabaseHas('fines', [
            'loan_id' => $loan->id,
            'amount' => 1500,
            'paid' => false,
        ]);
    }

    public function test_siswa_can_view_loan_history(): void
    {
        $siswa = $this->createSiswa();
        $this->actingAs($siswa);

        Livewire::test(LoanHistory::class)->assertStatus(200);
    }

    public function test_search_loan_by_student_name(): void
    {
        $this->actingAs($this->createAdmin());
        $siswa = $this->createSiswa();
        $book = $this->createBook();

        Loan::create([
            'user_id' => $siswa->id, 'book_id' => $book->id,
            'loan_date' => now(), 'due_date' => now()->addDays(7),
            'status' => 'active',
        ]);

        Livewire::test(LoanList::class)
            ->set('search', $siswa->name)
            ->assertSee($siswa->name);
    }
}
