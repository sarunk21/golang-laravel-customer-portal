<?php

use Illuminate\Support\Facades\Route;
use App\Http\Livewire\CustomerForm;
use App\Http\Livewire\CustomerList;

Route::get('/', CustomerList::class);
Route::get('/create', CustomerForm::class);
Route::get('/edit/{id}', CustomerForm::class);
