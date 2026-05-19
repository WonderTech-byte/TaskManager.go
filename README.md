# GoTask

Task manager REST API built with Go, Gin, GORM, MySQL, and JWT auth.

## Features

- User registration, login, and token refresh
- Protected task CRUD with task ownership checks
- `PUT` and `PATCH` task updates
- Status filtering and pagination on list endpoints
- Due dates on tasks
- Custom request logging, rate limiting, and recovery middleware

## Project Structure

```text
.
├── auth/
├── config/
├── db/
├── handlers/
├── middleware/
├── models/
├── routes/
├── main.go
└── .env.example
```

## Setup

1. Make sure a MySQL server is running and your MySQL user can create databases.
2. Copy `.env.example` to `.env` and fill in your credentials.
3. Install dependencies and run the server:

```bash
go mod tidy
go run .
```

The server starts on `http://localhost:8080` by default.

On startup the app runs `CREATE DATABASE IF NOT EXISTS` for `DB_NAME`, then connects and migrates the tables.

Swagger UI is available at `http://localhost:8080/swagger/index.html`.

## API

### Public

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `GET /ping`
- `GET /swagger/index.html`

### Protected

Send `Authorization: Bearer <token>`.

- `GET /api/v1/tasks`
- `POST /api/v1/tasks`
- `GET /api/v1/tasks/:id`
- `PUT /api/v1/tasks/:id`
- `PATCH /api/v1/tasks/:id`
- `DELETE /api/v1/tasks/:id`

## Notes

- `due_date` expects an RFC3339 timestamp, for example `2026-05-20T09:00:00Z`.
- `status` must be one of `pending`, `in_progress`, or `done`.
- Task listing supports `?status=pending&page=1&limit=10`.
- Regenerate Swagger docs with `go run github.com/swaggo/swag/cmd/swag@latest init -g main.go -o docs`.
