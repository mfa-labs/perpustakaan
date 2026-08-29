<?php

namespace Tests\Feature;

use App\Livewire\Announcement\AnnouncementList;
use App\Livewire\Announcement\AnnouncementForm;
use App\Livewire\PublicPage\Sop;
use App\Livewire\PublicPage\Profil;
use App\Livewire\PublicPage\Faq;
use App\Livewire\PublicPage\Pengumuman;
use App\Livewire\PublicPage\AnnouncementDetail;
use App\Livewire\Settings\SettingsPage;
use App\Models\Announcement;
use App\Models\Setting;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Livewire\Livewire;
use Tests\TestCase;

class AnnouncementAndSettingsTest extends TestCase
{
    use RefreshDatabase;

    private function createAdmin(): User
    {
        return User::factory()->create(['role' => 'admin']);
    }

    // Public pages

    public function test_sop_page_renders(): void
    {
        Setting::create(['key' => 'sop_content', 'value' => "## Tata Tertib\n### Peminjaman\n1. Boleh meminjam\n### Pengembalian\n1. Wajib dikembalikan"]);
        Livewire::test(Sop::class)->assertStatus(200)->assertSee('Peminjaman')->assertSee('Pengembalian');
    }

    public function test_profil_page_renders(): void
    {
        Setting::create(['key' => 'about_content', 'value' => "## Tentang\n### Visi\nMenjadi yang terbaik\n### Sejarah\nDidirikan tahun 2005"]);
        Livewire::test(Profil::class)->assertStatus(200)->assertSee('Visi')->assertSee('Sejarah');
    }

    public function test_faq_page_renders(): void
    {
        Setting::create(['key' => 'faq_content', 'value' => json_encode([
            ['question' => 'Apa itu perpustakaan?', 'answer' => 'Ini adalah perpustakaan.'],
        ])]);
        Livewire::test(Faq::class)->assertStatus(200)->assertSee('Apa itu perpustakaan?');
    }

    public function test_pengumuman_page_renders(): void
    {
        Livewire::test(Pengumuman::class)->assertStatus(200);
    }

    public function test_pengumuman_only_shows_published(): void
    {
        Announcement::create(['title' => 'Published', 'content' => 'Isi', 'is_published' => true, 'published_at' => now()]);
        Announcement::create(['title' => 'Draft', 'content' => 'Isi', 'is_published' => false]);

        Livewire::test(Pengumuman::class)
            ->assertSee('Published')
            ->assertDontSee('Draft');
    }

    public function test_announcement_detail_renders(): void
    {
        $item = Announcement::create(['title' => 'Test Ann', 'content' => 'Isi lengkap', 'is_published' => true, 'published_at' => now()]);
        Livewire::test(AnnouncementDetail::class, ['id' => $item->id])->assertStatus(200)->assertSee('Test Ann');
    }

    public function test_announcement_detail_404_for_unpublished(): void
    {
        $item = Announcement::create(['title' => 'Draft', 'content' => 'Isi', 'is_published' => false]);
        $this->get(route('public.announcement', $item->id))->assertNotFound();
    }

    // Admin

    public function test_admin_can_view_announcement_list(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(AnnouncementList::class)->assertStatus(200);
    }

    public function test_admin_can_toggle_publish(): void
    {
        $this->actingAs($this->createAdmin());
        $item = Announcement::create(['title' => 'Test', 'content' => 'Isi', 'is_published' => false]);

        Livewire::test(AnnouncementList::class)->call('togglePublish', $item->id);

        $this->assertDatabaseHas('announcements', ['id' => $item->id, 'is_published' => true]);
    }

    public function test_admin_can_create_announcement(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(AnnouncementForm::class)
            ->set('title', 'Pengumuman Baru')
            ->set('content', 'Isi pengumuman')
            ->call('save');

        $this->assertDatabaseHas('announcements', ['title' => 'Pengumuman Baru']);
    }

    public function test_admin_can_view_settings(): void
    {
        $this->actingAs($this->createAdmin());
        Livewire::test(SettingsPage::class)->assertStatus(200)->assertSee('Pengaturan');
    }

    public function test_admin_can_save_settings(): void
    {
        $this->actingAs($this->createAdmin());
        Setting::create(['key' => 'school_name', 'value' => 'Old Name']);

        Livewire::test(SettingsPage::class)
            ->set('school_name', 'New School Name')
            ->call('save');

        $this->assertDatabaseHas('settings', ['key' => 'school_name', 'value' => 'New School Name']);
    }
}
