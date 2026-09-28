<?php

namespace Tests\Feature;

use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Support\Facades\Hash;
use Tests\TestCase;

class ChangePasswordTest extends TestCase
{
    use RefreshDatabase;

    private function createUser(): User
    {
        return User::factory()->create(['password' => bcrypt('oldpassword')]);
    }

    public function test_authenticated_user_can_view_change_password_page(): void
    {
        $this->actingAs($this->createUser());

        $this->get(route('profile.change-password'))->assertStatus(200);
    }

    public function test_unauthenticated_user_redirected_to_login(): void
    {
        $this->get(route('profile.change-password'))->assertRedirect(route('login'));
    }

    public function test_user_can_change_password_with_correct_current_password(): void
    {
        $user = $this->createUser();
        $this->actingAs($user);

        $this->put(route('profile.update-password'), [
            'current_password' => 'oldpassword',
            'password' => 'newpassword123',
            'password_confirmation' => 'newpassword123',
        ])->assertRedirect();

        $user->refresh();
        $this->assertTrue(Hash::check('newpassword123', $user->password));
        $this->assertFalse(Hash::check('oldpassword', $user->password));
    }

    public function test_wrong_current_password_fails(): void
    {
        $user = $this->createUser();
        $this->actingAs($user);

        $this->put(route('profile.update-password'), [
            'current_password' => 'wrongpassword',
            'password' => 'newpassword123',
            'password_confirmation' => 'newpassword123',
        ])->assertSessionHasErrors('current_password');

        $user->refresh();
        $this->assertTrue(Hash::check('oldpassword', $user->password));
    }

    public function test_validation_requires_current_password(): void
    {
        $this->actingAs($this->createUser());

        $this->put(route('profile.update-password'), [
            'current_password' => '',
            'password' => 'newpassword123',
            'password_confirmation' => 'newpassword123',
        ])->assertSessionHasErrors('current_password');
    }

    public function test_validation_requires_password_minimum_8_characters(): void
    {
        $this->actingAs($this->createUser());

        $this->put(route('profile.update-password'), [
            'current_password' => 'oldpassword',
            'password' => 'short',
            'password_confirmation' => 'short',
        ])->assertSessionHasErrors('password');
    }

    public function test_validation_requires_password_confirmation(): void
    {
        $this->actingAs($this->createUser());

        $this->put(route('profile.update-password'), [
            'current_password' => 'oldpassword',
            'password' => 'newpassword123',
            'password_confirmation' => 'different',
        ])->assertSessionHasErrors('password');
    }
}
