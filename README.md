# Task Management REST API (Go + PostgreSQL)

API ini dibangun menggunakan Go, Gin, PostgreSQL, dan dilengkapi dengan service layer, validasi input, JWT authentication, serta cache sederhana menggunakan Redis-compatible in-memory cache.

---

## Fitur Utama

- CRUD task lengkap: create, read, update, delete
- Pagination, filter status, dan search berdasarkan title/description
- Validasi input yang lebih baik, termasuk:
  - title wajib diisi
  - status hanya boleh `pending` atau `completed`
  - due_date wajib format `YYYY-MM-DD`
  - due_date tidak boleh di masa lalu
- Concurrent execution pada query listing task menggunakan goroutine dan `sync.WaitGroup`
- JWT authentication untuk melindungi endpoint task
- Cache sederhana untuk hasil list task

---

## Struktur Proyek

- `cmd/api` → entry point aplikasi
- `internal/handler` → handler HTTP
- `internal/service` → logika bisnis
- `internal/repository` → akses database PostgreSQL
- `internal/domain` → model dan payload
- `internal/auth` → JWT
- `internal/middleware` → middleware auth
- `pkg/redis` → cache

---

## Persiapan Database PostgreSQL

Buat database dan tabel dengan menjalankan query berikut:

```sql
CREATE DATABASE task_db;

\c task_db;

CREATE TABLE IF NOT EXISTS tasks (
    id VARCHAR(36) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(20) NOT NULL CHECK (status IN ('pending', 'completed')),
    due_date DATE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_created ON tasks(created_at DESC);
```

---

## Environment Variable

Sebelum menjalankan aplikasi, pastikan environment berikut tersedia:

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=your_password
export DB_NAME=task_db
export DB_SSLMODE=disable
export PORT=8080
export JWT_SECRET=your-secret-key
```

Jika Anda menggunakan PowerShell Windows:

```powershell
$env:DB_HOST="localhost"
$env:DB_PORT="5432"
$env:DB_USER="postgres"
$env:DB_PASSWORD="your_password"
$env:DB_NAME="task_db"
$env:DB_SSLMODE="disable"
$env:PORT="8080"
$env:JWT_SECRET="your-secret-key"
```

---

## Menjalankan Aplikasi

```bash
go mod tidy
go run ./cmd/api
```

Server akan berjalan di:

```text
http://localhost:8080
```

---

## API Endpoints

### 1. Login untuk mendapatkan JWT

POST `/login`

Request body:

```json
{
  "username": "admin"
}
```

Response:

```json
{
  "token": "<jwt-token>"
}
```

---

### 2. Create Task

POST `/tasks`

Header:

```http
Authorization: Bearer <jwt-token>
```

Request body:

```json
{
  "title": "Task Title",
  "description": "Task Description",
  "status": "pending",
  "due_date": "2026-08-01"
}
```

Response:

```json
{
  "message": "Task created successfully",
  "task": {
    "id": "...",
    "title": "Task Title",
    "description": "Task Description",
    "status": "pending",
    "due_date": "2026-08-01"
  }
}
```

---

### 3. Get All Tasks

GET `/tasks`

Query parameters:

- `status` (optional): `pending` atau `completed`
- `page` (optional): default `1`
- `limit` (optional): default `10`
- `search` (optional): pencarian title/description

Header:

```http
Authorization: Bearer <jwt-token>
```

Response:

```json
{
  "tasks": [
    {
      "id": "...",
      "title": "Task Title",
      "description": "Task Description",
      "status": "pending",
      "due_date": "2026-08-01"
    }
  ],
  "pagination": {
    "current_page": 1,
    "total_pages": 1,
    "total_tasks": 1
  }
}
```

---

### 4. Get Task By ID

GET `/tasks/:id`

Header:

```http
Authorization: Bearer <jwt-token>
```

---

### 5. Update Task

PUT `/tasks/:id`

Header:

```http
Authorization: Bearer <jwt-token>
```

Request body:

```json
{
  "title": "Updated Task",
  "description": "Updated Description",
  "status": "completed",
  "due_date": "2026-08-02"
}
```

---

### 6. Delete Task

DELETE `/tasks/:id`

Header:

```http
Authorization: Bearer <jwt-token>
```

---

## Testing

Jalankan test:

```bash
go test ./...
```

---

## Catatan

- Cache saat ini menggunakan implementasi in-memory sederhana di `pkg/redis`.
- Jika ingin menggunakan Redis asli, bagian ini bisa dikembangkan lebih lanjut.
# Backend-Go
