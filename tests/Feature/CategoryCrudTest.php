<?php

namespace Tests\Feature;

use App\Livewire\Category\CategoryList;
use App\Models\Category;
use App\Models\User;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Livewire\Livewire;
use Tests\TestCase;

class CategoryCrudTest extends TestCase
{
    use RefreshDatabase;

    private function createAdmin(): User
    {
        return User::factory()->create(['role' => 'admin']);
    }

    public function test_admin_can_view_category_list(): void
    {
        $this->actingAs($this->createAdmin());

        Livewire::test(CategoryList::class)->assertStatus(200);
    }

    public function test_admin_can_create_category(): void
    {
        $this->actingAs($this->createAdmin());

        $this->post(route('admin.categories.store'), [
            'name' => 'Sains',
            'description' => 'Buku sains populer',
        ])->assertRedirect(route('admin.categories.index'));

        $this->assertDatabaseHas('categories', ['name' => 'Sains']);
    }

    public function test_admin_can_edit_category(): void
    {
        $this->actingAs($this->createAdmin());
        $cat = Category::create(['name' => 'Fiksi']);

        $this->put(route('admin.categories.update', $cat->id), [
            'name' => 'Fiksi & Novel',
            'description' => null,
        ])->assertRedirect(route('admin.categories.index'));

        $this->assertDatabaseHas('categories', ['id' => $cat->id, 'name' => 'Fiksi & Novel']);
    }

    public function test_admin_can_delete_category(): void
    {
        $this->actingAs($this->createAdmin());
        $cat = Category::create(['name' => 'Fiksi']);

        $this->delete(route('admin.categories.destroy', $cat->id))
            ->assertRedirect(route('admin.categories.index'));

        $this->assertDatabaseMissing('categories', ['id' => $cat->id]);
    }

    public function test_validation_requires_name(): void
    {
        $this->actingAs($this->createAdmin());

        $this->post(route('admin.categories.store'), [
            'name' => '',
        ])->assertSessionHasErrors('name');
    }
}
