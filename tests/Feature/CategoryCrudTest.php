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

        Livewire::test(CategoryList::class)
            ->call('openForm')
            ->assertSet('showForm', true)
            ->set('name', 'Sains')
            ->set('description', 'Buku sains populer')
            ->call('save')
            ->assertSet('showForm', false);

        $this->assertDatabaseHas('categories', ['name' => 'Sains']);
    }

    public function test_admin_can_edit_category(): void
    {
        $this->actingAs($this->createAdmin());
        $cat = Category::create(['name' => 'Fiksi']);

        Livewire::test(CategoryList::class)
            ->call('openForm', $cat->id)
            ->assertSet('name', 'Fiksi')
            ->set('name', 'Fiksi & Novel')
            ->call('save');

        $this->assertDatabaseHas('categories', ['id' => $cat->id, 'name' => 'Fiksi & Novel']);
    }

    public function test_admin_can_delete_category(): void
    {
        $this->actingAs($this->createAdmin());
        $cat = Category::create(['name' => 'Fiksi']);

        Livewire::test(CategoryList::class)
            ->call('confirmDelete', $cat->id)
            ->assertSet('showDeleteModal', true)
            ->call('delete')
            ->assertSet('showDeleteModal', false);

        $this->assertDatabaseMissing('categories', ['id' => $cat->id]);
    }

    public function test_validation_requires_name(): void
    {
        $this->actingAs($this->createAdmin());

        Livewire::test(CategoryList::class)
            ->call('openForm')
            ->set('name', '')
            ->call('save')
            ->assertHasErrors('name');
    }
}
