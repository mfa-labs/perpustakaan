<?php

namespace App\Livewire\Report;

use App\Models\VisitLog;
use Carbon\Carbon;
use Livewire\Component;

class ReportVisit extends Component
{
    public string $dateFrom = '';
    public string $dateTo = '';

    public function mount(): void
    {
        $this->dateFrom = request('date_from', now()->subDays(6)->format('Y-m-d'));
        $this->dateTo = request('date_to', now()->format('Y-m-d'));
    }

    public function filter(): void
    {
        // properties already bound via wire:model.live, render uses them
    }

    public function exportCsv(): \Symfony\Component\HttpFoundation\StreamedResponse
    {
        $data = $this->getData();

        $callback = function () use ($data) {
            $handle = fopen('php://output', 'w');
            fputcsv($handle, ['Tanggal', 'Check-In', 'Check-Out', 'Rata-rata Durasi (menit)']);
            foreach ($data as $row) {
                fputcsv($handle, [
                    $row['date'],
                    $row['check_in'],
                    $row['check_out'],
                    $row['avg_duration'],
                ]);
            }
            fclose($handle);
        };

        $filename = "laporan-kunjungan-{$this->dateFrom}-sd-{$this->dateTo}.csv";

        return response()->stream($callback, 200, [
            'Content-Type' => 'text/csv',
            'Content-Disposition' => "attachment; filename=\"{$filename}\"",
        ]);
    }

    private function getData(): array
    {
        $from = Carbon::parse($this->dateFrom)->startOfDay();
        $to = Carbon::parse($this->dateTo)->endOfDay();

        $logs = VisitLog::whereBetween('entry_time', [$from, $to])->get();

        $grouped = $logs->groupBy(fn($log) => Carbon::parse($log->entry_time)->format('Y-m-d'));

        $data = [];
        $current = $from->copy();

        while ($current->lte($to)) {
            $dateKey = $current->format('Y-m-d');
            $dayLogs = $grouped->get($dateKey, collect());

            $checkIn = $dayLogs->count();
            $checkOut = $dayLogs->whereNotNull('exit_time')->count();

            $durations = $dayLogs->filter(fn($l) => $l->exit_time)
                ->map(fn($l) => Carbon::parse($l->entry_time)->diffInMinutes(Carbon::parse($l->exit_time)));
            $avgDuration = $durations->count() > 0 ? round($durations->avg()) : 0;

            $data[] = [
                'date' => $current->format('d M Y'),
                'day' => $current->locale('id')->isoFormat('dddd'),
                'check_in' => $checkIn,
                'check_out' => $checkOut,
                'avg_duration' => $avgDuration,
            ];

            $current->addDay();
        }

        return $data;
    }

    private function getChartData(): array
    {
        $data = $this->getData();
        return [
            'labels' => array_map(fn($d) => $d['day'] . ', ' . $d['date'], $data),
            'check_in' => array_column($data, 'check_in'),
            'check_out' => array_column($data, 'check_out'),
        ];
    }

    public function render()
    {
        $data = $this->getData();
        $chartData = $this->getChartData();
        $totalCheckIn = array_sum(array_column($data, 'check_in'));
        $totalCheckOut = array_sum(array_column($data, 'check_out'));
        $avgDuration = collect($data)->where('avg_duration', '>', 0)->avg('avg_duration');

        return view('livewire.report.report-visit', compact(
            'data', 'chartData', 'totalCheckIn', 'totalCheckOut', 'avgDuration'
        ))->layout('components.layouts.app', ['title' => 'Laporan Kunjungan']);
    }
}
