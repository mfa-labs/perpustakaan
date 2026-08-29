<?php

namespace Tests\Feature;

use App\Livewire\GuestBook\GuestBookForm;
use App\Livewire\GuestBook\GuestBookList;
use App\Livewire\VisitLog\VisitLogForm;
use App\Livewire\VisitLog\VisitLogList;
use App\Models\GuestBook;
use App\Models\User;
use App\Models\VisitLog;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Livewire\Livewire;
use Tests\TestCase;

class GuestBookVisitLogTest extends TestCase
{
    use RefreshDatabase;

    private function createAdmin(): User
    {
        return User::factory()->create(['role' => 'admin']);
    }

    public function test_guest_can_submit_guest_book(): void
    {
        Livewire::test(GuestBookForm::class)
            ->set('name', 'Budi')
            ->set('email', 'budi@test.com')
            ->set('subject', 'Saran')
            ->set('message', 'Perbanyak koleksi buku sains')
            ->call('submit');

        $this->assertDatabaseHas('guest_books', [
            'name' => 'Budi',
            'is_approved' => false,
        ]);
    }

    public function test_guest_book_requires_name_and_message(): void
    {
        Livewire::test(GuestBookForm::class)
            ->set('name', '')
            ->set('email', '')
            ->set('subject', '')
            ->set('message', '')
            ->call('submit')
            ->assertHasErrors(['name', 'email', 'subject', 'message']);
    }

    public function test_admin_can_view_guest_book_list(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(GuestBookList::class)->assertStatus(200);
    }

    public function test_admin_can_approve_guest_book(): void
    {
        $this->actingAs($this->createAdmin());
        $item = GuestBook::create([
            'name' => 'Budi', 'visit_type' => 'saran', 'message' => 'Pesan', 'is_approved' => false,
        ]);

        Livewire::test(GuestBookList::class)
            ->call('approve', $item->id);

        $this->assertDatabaseHas('guest_books', ['id' => $item->id, 'is_approved' => true]);
    }

    public function test_guest_can_check_in(): void
    {
        Livewire::test(VisitLogForm::class)
            ->set('tab', 'siswa')
            ->set('nisn', '0081234001')
            ->call('checkIn');

        $this->assertDatabaseHas('visit_logs', [
            'nisn' => '0081234001',
        ]);
    }

    public function test_check_in_requires_nisn_for_siswa(): void
    {
        Livewire::test(VisitLogForm::class)
            ->set('tab', 'siswa')
            ->set('nisn', '')
            ->call('checkIn')
            ->assertHasErrors('nisn');
    }

    public function test_guest_can_check_in_as_non_member(): void
    {
        Livewire::test(VisitLogForm::class)
            ->set('tab', 'umum')
            ->set('name', 'Budi')
            ->set('institution', 'SMAN 1 Jakarta')
            ->call('checkIn');

        $this->assertDatabaseHas('visit_logs', [
            'name' => 'Budi',
            'institution' => 'SMAN 1 Jakarta',
        ]);
    }

    public function test_admin_can_view_visit_log_list(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(VisitLogList::class)->assertStatus(200);
    }

    public function test_admin_can_check_out_visitor(): void
    {
        $this->actingAs($this->createAdmin());
        $log = VisitLog::create([
            'name' => 'Siswa Test', 'nisn' => '0081234001', 'entry_time' => now(),
        ]);

        Livewire::test(VisitLogList::class)
            ->call('checkOut', $log->id);

        $this->assertDatabaseHas('visit_logs', ['id' => $log->id]);
        $this->assertNotNull(VisitLog::find($log->id)->exit_time);
    }
}
