<?php

namespace App\Http\Livewire;

use Livewire\Component;
use App\Services\BookingApiService;
use Illuminate\Http\Request;

class CustomerForm extends Component
{
    public $customer_id = null;
    public $name;
    public $dob;
    public $nationality_id;
    public $email;
    public $phone_number;

    public $families = [];

    public $nationalities = [];

    public function mount(BookingApiService $apiService, Request $request, $id = null)
    {
        $this->nationalities = $apiService->getNationalities();

        if ($id) {
            $this->customer_id = $id;
            $this->loadData($apiService, $id);
        }
    }

    public function loadData(BookingApiService $apiService, $id)
    {
        $customer = $apiService->getCustomer($id);
        if ($customer) {
            $this->name = $customer['name'];
            $this->dob = date('Y-m-d', strtotime($customer['dob']));
            $this->nationality_id = $customer['nationality_id'];
            $this->email = $customer['email'];
            $this->phone_number = $customer['phone_number'];

            $this->families = array_map(function ($f) {
                $f['dob'] = date('Y-m-d', strtotime($f['dob']));
                return $f;
            }, $customer['families'] ?? []);
        }
    }

    public function addFamily()
    {
        $this->families[] = [
            'name' => '',
            'relationship' => '',
            'dob' => ''
        ];
    }

    public function removeFamily($index)
    {
        unset($this->families[$index]);
        $this->families = array_values($this->families);
    }

    public function submit(BookingApiService $apiService)
    {
        $this->validate([
            'name' => 'required',
            'dob' => 'required|date',
            'nationality_id' => 'required',
            'email' => 'required|email',
            'phone_number' => 'required',
            'families.*.name' => 'required',
            'families.*.relationship' => 'required',
            'families.*.dob' => 'required|date',
        ]);

        $payload = [
            'nationality_id' => (int) $this->nationality_id,
            'name' => $this->name,
            'dob' => $this->dob,
            'email' => $this->email,
            'phone_number' => $this->phone_number,
            'families' => $this->families
        ];

        try {
            if ($this->customer_id) {
                $apiService->updateCustomer($this->customer_id, $payload);
                session()->flash('message', 'Customer updated successfully!');
            } else {
                $apiService->createCustomer($payload);
                session()->flash('message', 'Customer created successfully!');
                $this->reset(['name', 'dob', 'nationality_id', 'email', 'phone_number', 'families']);
                $this->customer_id = null;
            }
        } catch (\Exception $e) {
            session()->flash('error', 'Failed not save customer: ' . $e->getMessage());
        }
    }

    public function render()
    {
        return view('livewire.customer-form')
            ->layout('layouts.app');
    }
}
