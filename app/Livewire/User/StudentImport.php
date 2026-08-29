<?php

namespace App\Livewire\User;

use App\Models\User;
use Livewire\Component;
use Livewire\WithFileUploads;
use Illuminate\Support\Facades\Hash;

class StudentImport extends Component
{
    use WithFileUploads;

    public $csvFile;
    public array $preview = [];
    public array $errors = [];
    public int $totalRows = 0;
    public int $successCount = 0;
    public bool $imported = false;
    public bool $done = false;

    public function updatedCsvFile(): void
    {
        $this->preview = [];
        $this->errors = [];
        $this->done = false;
        $this->imported = false;

        if ($this->csvFile) {
            $rows = $this->parseCsv();
            $this->totalRows = count($rows);
            $this->preview = array_slice($rows, 0, 10);
        }
    }

    private function parseCsv(): array
    {
        $path = $this->csvFile->getRealPath();
        $handle = fopen($path, 'r');
        $headers = fgetcsv($handle);
        $headers = array_map('trim', $headers);

        $rows = [];
        while (($row = fgetcsv($handle)) !== false) {
            if (count($row) === count($headers)) {
                $rows[] = array_combine($headers, $row);
            }
        }
        fclose($handle);
        return $rows;
    }

    public function import(): void
    {
        if (!$this->csvFile) {
            $this->errors[] = 'Pilih file CSV terlebih dahulu.';
            return;
        }

        $rows = $this->parseCsv();
        $this->totalRows = count($rows);
        $this->errors = [];
        $this->successCount = 0;

        foreach ($rows as $index => $row) {
            $line = $index + 2;

            $nisn = $row['nisn'] ?? '';
            $name = $row['name'] ?? $row['nama'] ?? '';
            $email = $row['email'] ?? '';
            $password = $row['password'] ?? 'password';

            if (empty($nisn) || empty($name)) {
                $this->errors[] = "Baris {$line}: NISN dan Nama wajib diisi.";
                continue;
            }

            if (User::where('nisn', $nisn)->exists()) {
                $this->errors[] = "Baris {$line}: NISN {$nisn} sudah terdaftar.";
                continue;
            }

            if (empty($email)) {
                $email = $nisn . '@siswa.sch.id';
            }

            User::create([
                'nisn' => $nisn,
                'name' => $name,
                'email' => $email,
                'password' => Hash::make($password),
                'role' => 'siswa',
            ]);

            $this->successCount++;
        }

        $this->done = true;
        $this->imported = $this->successCount > 0;
    }

    public function resetImport(): void
    {
        $this->csvFile = null;
        $this->preview = [];
        $this->errors = [];
        $this->totalRows = 0;
        $this->successCount = 0;
        $this->imported = false;
        $this->done = false;
    }

    public function render()
    {
        return view('livewire.user.student-import')
            ->layout('components.layouts.app', ['title' => 'Import Data Siswa']);
    }
}
