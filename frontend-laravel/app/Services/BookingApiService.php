<?php

namespace App\Services;

use GuzzleHttp\Client;

class BookingApiService
{
    protected $client;
    protected $baseUrl;

    public function __construct()
    {
        $this->baseUrl = env('GO_API_URL', 'http://localhost:8080');
        $this->client = new Client([
            'base_uri' => $this->baseUrl,
            'timeout'  => 5.0,
        ]);
    }

    public function getNationalities()
    {
        try {
            $response = $this->client->get('/nationality');
            return json_decode($response->getBody(), true);
        } catch (\Exception $e) {
            return [];
        }
    }

    public function getCustomers()
    {
        try {
            $response = $this->client->get('/customer');
            return json_decode($response->getBody(), true);
        } catch (\Exception $e) {
            return [];
        }
    }

    public function getCustomer($id)
    {
        $response = $this->client->get("/customer/{$id}");
        return json_decode($response->getBody(), true);
    }

    public function createCustomer($data)
    {
        $response = $this->client->post('/customer', [
            'json' => $data
        ]);

        return json_decode($response->getBody(), true);
    }

    public function updateCustomer($id, $data)
    {
        $response = $this->client->put("/customer/{$id}", [
            'json' => $data
        ]);

        return json_decode($response->getBody(), true);
    }

    public function deleteCustomer($id)
    {
        $this->client->delete("/customer/{$id}");
        return true;
    }
}
