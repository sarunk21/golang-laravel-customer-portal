<?php

namespace App\Http\Livewire;

use Livewire\Component;
use App\Services\BookingApiService;

class CustomerList extends Component
{
    public function delete($id, BookingApiService $apiService)
    {
        try {
            $apiService->deleteCustomer($id);
            session()->flash('message', 'Customer deleted successfully!');
        } catch (\Exception $e) {
            session()->flash('error', 'Failed to delete customer.');
        }
    }

    public function render(BookingApiService $apiService)
    {
        $customers = $apiService->getCustomers();
        return view('livewire.customer-list', compact('customers'))
            ->layout('layouts.app');
    }
}
