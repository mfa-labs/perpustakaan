<?php

namespace App\Livewire\Settings;

use App\Models\Setting;
use Livewire\Component;

class SettingsPage extends Component
{
    public string $school_name = '';
    public string $library_name = '';
    public string $address = '';
    public string $phone = '';
    public string $email = '';
    public string $opening_hours_weekday = '';
    public string $opening_hours_saturday = '';
    public string $max_borrow = '';
    public string $loan_days = '';
    public string $fine_per_day = '';
    public string $max_extension = '';
    public string $sop_content = '';
    public string $about_content = '';
    public array $faq_items = [];

    public function mount(): void
    {
        $this->school_name = Setting::getValue('school_name', 'SMP Negeri 1 Jakarta');
        $this->library_name = Setting::getValue('library_name', 'Perpustakaan');
        $this->address = Setting::getValue('address', '');
        $this->phone = Setting::getValue('phone', '');
        $this->email = Setting::getValue('email', '');
        $this->opening_hours_weekday = Setting::getValue('opening_hours_weekday', '07.00 - 15.00');
        $this->opening_hours_saturday = Setting::getValue('opening_hours_saturday', '07.00 - 12.00');
        $this->max_borrow = Setting::getValue('max_borrow', '3');
        $this->loan_days = Setting::getValue('loan_days', '7');
        $this->fine_per_day = Setting::getValue('fine_per_day', '500');
        $this->max_extension = Setting::getValue('max_extension', '1');
        $this->sop_content = Setting::getValue('sop_content', '');
        $this->about_content = Setting::getValue('about_content', '');

        $raw = Setting::getValue('faq_content', '[]');
        $decoded = json_decode($raw, true);
        $this->faq_items = is_array($decoded) ? $decoded : [];
    }

    public function addFaqItem(): void
    {
        $this->faq_items[] = ['question' => '', 'answer' => ''];
    }

    public function removeFaqItem(int $index): void
    {
        unset($this->faq_items[$index]);
        $this->faq_items = array_values($this->faq_items);
    }

    public function save()
    {
        $fields = [
            'school_name', 'library_name', 'address', 'phone', 'email',
            'opening_hours_weekday', 'opening_hours_saturday',
            'max_borrow', 'loan_days', 'fine_per_day', 'max_extension',
            'sop_content', 'about_content',
        ];

        foreach ($fields as $field) {
            Setting::setValue($field, $this->$field);
        }

        Setting::setValue('faq_content', json_encode($this->faq_items));

        session()->flash('success', 'Pengaturan berhasil disimpan.');
    }

    public function render()
    {
        return view('livewire.settings.settings-page')
            ->layout('components.layouts.app', ['title' => 'Pengaturan']);
    }
}
