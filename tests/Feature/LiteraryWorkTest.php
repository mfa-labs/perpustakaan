<?php

namespace Tests\Feature;

use App\Livewire\PublicPage\Statistik;
use App\Livewire\PublicPage\PojokLiterasi;
use App\Livewire\PublicPage\LiteraryWorkDetail;
use App\Livewire\PublicPage\SubmitForm;
use App\Livewire\LiteraryWork\LiteraryWorkList;
use App\Livewire\LiteraryWork\LiteraryWorkForm;
use App\Models\LiteraryWork;
use App\Models\User;
use App\Models\PageVisit;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Livewire\Livewire;
use Tests\TestCase;

class LiteraryWorkTest extends TestCase
{
    use RefreshDatabase;

    private function createAdmin(): User
    {
        return User::factory()->create(['role' => 'admin']);
    }

    public function test_statistik_page_renders(): void
    {
        Livewire::test(Statistik::class)->assertStatus(200);
    }

    public function test_pojok_literasi_page_renders(): void
    {
        Livewire::test(PojokLiterasi::class)->assertStatus(200);
    }

    public function test_pojok_literasi_only_shows_approved_works(): void
    {
        LiteraryWork::create([
            'title' => 'Approved Work',
            'author_name' => 'Budi',
            'category' => 'cerpen',
            'content' => 'Isi cerpen',
            'is_approved' => true,
            'published_at' => now(),
        ]);

        LiteraryWork::create([
            'title' => 'Pending Work',
            'author_name' => 'Andi',
            'category' => 'puisi',
            'content' => 'Isi puisi',
            'is_approved' => false,
        ]);

        Livewire::test(PojokLiterasi::class)
            ->assertSee('Approved Work')
            ->assertDontSee('Pending Work');
    }

    public function test_literary_work_detail_page_renders(): void
    {
        $work = LiteraryWork::create([
            'title' => 'Cerpen Test',
            'author_name' => 'Budi',
            'category' => 'cerpen',
            'content' => 'Isi cerpen lengkap',
            'is_approved' => true,
            'published_at' => now(),
        ]);

        Livewire::test(LiteraryWorkDetail::class, ['id' => $work->id])
            ->assertStatus(200)
            ->assertSee('Cerpen Test')
            ->assertSee('Budi');
    }

    public function test_literary_work_detail_404_for_unapproved(): void
    {
        $work = LiteraryWork::create([
            'title' => 'Pending Work',
            'author_name' => 'Budi',
            'category' => 'cerpen',
            'content' => 'Isi',
            'is_approved' => false,
        ]);

        $this->get(route('public.literary-work', $work->id))->assertNotFound();
    }

    public function test_submit_form_creates_work(): void
    {
        Livewire::test(SubmitForm::class)
            ->set('author_name', 'Siswa Test')
            ->set('author_class', 'IX A')
            ->set('title', 'Karya Saya')
            ->set('category', 'puisi')
            ->set('content', 'Isi puisi saya')
            ->call('submit');

        $this->assertDatabaseHas('literary_works', [
            'title' => 'Karya Saya',
            'author_name' => 'Siswa Test',
            'is_approved' => false,
        ]);
    }

    public function test_submit_form_validates_required_fields(): void
    {
        Livewire::test(SubmitForm::class)
            ->set('author_name', '')
            ->set('title', '')
            ->set('content', '')
            ->call('submit')
            ->assertHasErrors(['author_name', 'title', 'content']);
    }

    public function test_admin_can_view_literary_work_list(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(LiteraryWorkList::class)->assertStatus(200);
    }

    public function test_admin_can_approve_work(): void
    {
        $this->actingAs($this->createAdmin());
        $work = LiteraryWork::create([
            'title' => 'Pending',
            'author_name' => 'Budi',
            'category' => 'cerpen',
            'content' => 'Isi',
            'is_approved' => false,
        ]);

        Livewire::test(LiteraryWorkList::class)
            ->call('approve', $work->id);

        $this->assertDatabaseHas('literary_works', [
            'id' => $work->id,
            'is_approved' => true,
        ]);
    }

    public function test_admin_can_toggle_featured(): void
    {
        $this->actingAs($this->createAdmin());
        $work = LiteraryWork::create([
            'title' => 'Karya',
            'author_name' => 'Budi',
            'category' => 'cerpen',
            'content' => 'Isi',
            'is_approved' => true,
            'is_featured' => false,
        ]);

        Livewire::test(LiteraryWorkList::class)
            ->call('toggleFeatured', $work->id);

        $this->assertDatabaseHas('literary_works', [
            'id' => $work->id,
            'is_featured' => true,
        ]);
    }

    public function test_admin_can_create_work(): void
    {
        $this->actingAs($this->createAdmin());

        Livewire::test(LiteraryWorkForm::class)
            ->set('author_name', 'Admin Entry')
            ->set('title', 'Karya Admin')
            ->set('category', 'esai')
            ->set('content', 'Isi esai')
            ->call('save');

        $this->assertDatabaseHas('literary_works', [
            'title' => 'Karya Admin',
            'author_name' => 'Admin Entry',
        ]);
    }

    public function test_admin_can_edit_work(): void
    {
        $this->actingAs($this->createAdmin());
        $work = LiteraryWork::create([
            'title' => 'Old Title',
            'author_name' => 'Budi',
            'category' => 'cerpen',
            'content' => 'Isi',
            'is_approved' => false,
        ]);

        Livewire::test(LiteraryWorkForm::class, ['id' => $work->id])
            ->set('title', 'New Title')
            ->call('save');

        $this->assertDatabaseHas('literary_works', [
            'id' => $work->id,
            'title' => 'New Title',
        ]);
    }

    public function test_middleware_tracks_page_visits(): void
    {
        $this->get('/');
        $this->assertDatabaseHas('page_visits', ['path' => '/']);
    }
}
