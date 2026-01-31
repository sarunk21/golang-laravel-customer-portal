# Golang Laravel Customer Portal

This repository contains a full-stack Customer Management solution built with Golang and Laravel.

## Project Structure

*   **/backend-go**: REST API built with Go (Golang).
*   **/frontend-laravel**: Web interface built with Laravel & Livewire.
*   **/database-schema**: SQL scripts for database initialization.

## Prerequisites

*   Go 1.18+
*   PHP 8.0+
*   Composer
*   PostgreSQL

## Setup Instructions

### 1. Database Setup
Create a PostgreSQL database and import the schema:
```bash
psql -U your_user -d your_db -f database-schema/schema.sql
```

### 2. Backend (Go)
Navigate to the `backend-go` directory.

Copy the environment file:
```bash
cp .env.example .env
```
Update `.env` with your database credentials.

Run the server:
```bash
go mod tidy
go run cmd/main.go cmd/wire_gen.go
```
The server will start on `http://localhost:8080`.

### 3. Frontend (Laravel)
Navigate to the `frontend-laravel` directory.

Install dependencies:
```bash
composer install
npm install
```

Copy the environment file:
```bash
cp .env.example .env
```
Update `.env` with your database config (if needed) and point to the Go API:
```
GO_API_URL=http://localhost:8080
```

Run the application:
```bash
php artisan key:generate
php artisan serve
```
Access the application at `http://localhost:8000`.

## Features

*   **Nationality API**: Fetch list of nationalities.
*   **Customer CRUD**: Create, Read, Update, Delete customers.
*   **Family Transaction**: Adding/modifying a customer automatically handles their family list in a single database transaction.

## Tech Stack

*   **Backend**: Go, Gorilla Mux, Google Wire, Lib/PQ.
*   **Frontend**: Laravel 9, Livewire, TailwindCSS.
*   **Database**: PostgreSQL.