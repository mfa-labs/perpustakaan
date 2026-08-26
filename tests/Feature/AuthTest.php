<?php

namespace Tests\Feature;

use App\Livewire\Auth\Login;
use App\Livewire\Auth\Register;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Livewire\Livewire;
use Tests\TestCase;

class AuthTest extends TestCase
{
    use RefreshDatabase;

    public function test_login_page_renders(): void
    {
        $this->get('/login')->assertStatus(200);
    }

    public function test_register_page_renders(): void
    {
        $this->get('/register')->assertStatus(200);
    }

    public function test_admin_login_via_livewire(): void
    {
        User::factory()->create([
            'email' => 'admin@test.com',
            'password' => bcrypt('password'),
            'role' => 'admin',
        ]);

        Livewire::test(Login::class)
            ->set('credentials', 'admin@test.com')
            ->set('password', 'password')
            ->call('login')
            ->assertRedirect(route('admin.dashboard'));
    }

    public function test_pustakawan_login_via_livewire(): void
    {
        User::factory()->create([
            'email' => 'pus@test.com',
            'password' => bcrypt('password'),
            'role' => 'pustakawan',
        ]);

        Livewire::test(Login::class)
            ->set('credentials', 'pus@test.com')
            ->set('password', 'password')
            ->call('login')
            ->assertRedirect(route('pustakawan.dashboard'));
    }

    public function test_siswa_login_with_nisn_via_livewire(): void
    {
        User::factory()->create([
            'nisn' => '0081234001',
            'email' => 'siswa@test.com',
            'password' => bcrypt('password'),
            'role' => 'siswa',
        ]);

        Livewire::test(Login::class)
            ->set('credentials', '0081234001')
            ->set('password', 'password')
            ->call('login')
            ->assertRedirect(route('siswa.dashboard'));
    }

    public function test_wrong_password_shows_error(): void
    {
        User::factory()->create([
            'email' => 'admin@test.com',
            'password' => bcrypt('password'),
            'role' => 'admin',
        ]);

        Livewire::test(Login::class)
            ->set('credentials', 'admin@test.com')
            ->set('password', 'wrong-password')
            ->call('login')
            ->assertHasErrors('credentials');
    }

    public function test_siswa_register_via_livewire(): void
    {
        Livewire::test(Register::class)
            ->set('nisn', '0081234099')
            ->set('name', 'Test Siswa')
            ->set('email', 'test@siswa.sch.id')
            ->set('password', 'password')
            ->set('password_confirmation', 'password')
            ->call('register')
            ->assertRedirect(route('siswa.dashboard'));

        $this->assertDatabaseHas('users', [
            'nisn' => '0081234099',
            'role' => 'siswa',
        ]);
    }

    public function test_unauthenticated_redirected(): void
    {
        $this->get('/admin/dashboard')->assertRedirect('/login');
    }

    public function test_admin_can_access_dashboard(): void
    {
        $user = User::factory()->create(['role' => 'admin']);
        $this->actingAs($user);

        Livewire::test(\App\Livewire\Dashboard\DashboardAdmin::class)
            ->assertStatus(200);
    }

    public function test_siswa_cannot_access_admin_dashboard(): void
    {
        $user = User::factory()->create(['role' => 'siswa']);
        $this->actingAs($user);

        $this->get('/admin/dashboard')->assertStatus(403);
    }

    public function test_logout(): void
    {
        $user = User::factory()->create(['role' => 'admin']);
        $this->actingAs($user);

        $this->post('/logout')->assertRedirect('/');
        $this->assertGuest();
    }
}
