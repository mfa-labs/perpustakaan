<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;

class VisitLog extends Model
{
    use HasFactory;

    protected $fillable = [
        'name',
        'nisn',
        'identity_number',
        'institution',
        'entry_time',
        'exit_time',
        'keterangan',
    ];

    protected $casts = [
        'entry_time' => 'datetime',
        'exit_time' => 'datetime',
    ];

    public function isStillInside(): bool
    {
        return $this->exit_time === null;
    }
}
