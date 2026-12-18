# olx-api

A small REST API for a classified listings service, written in Go. It stores listings in PostgreSQL and exposes endpoints to list, create, and delete them.

## Features

- Create, list, and delete listings
- Offset pagination on the listings endpoint
- Request validation with clear field-level error messages
- Consistent JSON error responses
- Request ID middleware (`X-Request-Id`) for tracing
- Structured JSON logging with `slog`
- Database migrations and seed data

## Tech Stack

- **Language:** Go 1.26
- **Router:** Standard library `net/http` (`ServeMux`)
- **Database:** PostgreSQL, accessed with `pgx/v5`
- **Migrations:** `golang-migrate`
- **Config:** Environment variables loaded with `godotenv`

## Project Structure

```
.
├── cmd/
│   ├── api/            # HTTP server entrypoint
│   └── migrate/        # Database migration entrypoint
├── internal/
│   ├── config/         # Environment configuration
│   ├── db/             # Database connection setup
│   ├── dto/            # Request/response types and validation
│   ├── handlers/       # HTTP handlers
│   ├── httpx/          # JSON error helpers
│   └── middleware/     # Request ID middleware
├── migrations/         # SQL migration files
├── seeds/              # Sample data
├── Makefile
└── go.mod
```

## Prerequisites

- Go 1.26 or newer
- PostgreSQL 13 or newer (with `gen_random_uuid()`, included by default)

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/surajit20107/olx-api.git
cd olx-api
```

### 2. Configure environment variables

Create a `.env` file in the project root:

```env
PORT=8080
ENV=development
DATABASE_URL=postgres://user:password@localhost:5432/olx?sslmode=disable
```

| Variable       | Description                                                | Required |
| -------------- | ---------------------------------------------------------- | -------- |
| `PORT`         | Port the HTTP server listens on                            | Yes      |
| `ENV`          | Application environment (e.g. `development`, `production`) | Yes      |
| `DATABASE_URL` | PostgreSQL connection string                               | Yes      |

The application stops on startup if any required variable is missing.

### 3. Run database migrations

```bash
make migrate-up
```

To roll back the last migration:

```bash
make migrate-down
```

To load sample data:

```bash
psql "$DATABASE_URL" -f seeds/listing.sql
```

### 4. Start the server

```bash
make run
```

The server starts on `http://localhost:<PORT>`.

## API Reference

All responses are JSON.

### Health check

```
GET /healthz
```

Response `200 OK`:

```json
{ "status": "ok" }
```

### List listings

```
GET /listings?limit=20&offset=0
```

Returns listings, newest first, with offset pagination.

Query parameters:

| Parameter | Default | Rules                                                   | Description   |
| --------- | ------- | ------------------------------------------------------- | ------------- |
| `limit`   | `20`    | Positive integer. Values above `50` are reduced to `50` | Rows per page |
| `offset`  | `0`     | Non-negative integer                                    | Rows to skip  |

A missing parameter uses its default. An invalid value returns `400 Bad Request` with code `bad_request`.

Response `200 OK`:

```json
{
  "data": [
    {
      "id": "3f7c1a9e-8c2b-4c4b-9f1a-1b2c3d4e5f6a",
      "title": "iPhone 13 - 128GB",
      "description": "Excellent condition, no scratches, battery health 89%.",
      "price": 28000,
      "city": "Kolkata",
      "created_at": "2026-12-17T10:00:00Z"
    }
  ],
  "meta": {
    "total": 50,
    "limit": 20,
    "offset": 0,
    "has_more": true
  }
}
```

`meta` fields:

| Field      | Description                                   |
| ---------- | --------------------------------------------- |
| `total`    | Total number of listings                      |
| `limit`    | Limit used for this page                      |
| `offset`   | Offset used for this page                     |
| `has_more` | `true` if more listings exist after this page |

### Create a listing

```
POST /listings
Content-Type: application/json
```

Request body:

```json
{
  "title": "iPhone 13 - 128GB",
  "description": "Excellent condition, no scratches, battery health 89%.",
  "price": 28000,
  "city": "Kolkata"
}
```

Validation rules:

| Field         | Rules                            |
| ------------- | -------------------------------- |
| `title`       | Required, 3 to 120 characters    |
| `description` | Required, 10 to 1000 characters  |
| `price`       | Required, must be greater than 0 |
| `city`        | Required, 2 to 100 characters    |

Response `201 Created`:

```json
{
  "id": "3f7c1a9e-8c2b-4c4b-9f1a-1b2c3d4e5f6a",
  "title": "iPhone 13 - 128GB",
  "created_at": "2026-12-17T10:00:00Z"
}
```

### Delete a listing

```
DELETE /listings/{id}
```

Response `204 No Content`.

### Error format

All errors use the same envelope:

```json
{
  "error": {
    "code": "validation_failed",
    "message": "title: must not be empty"
  }
}
```

| Code                | Meaning                                 |
| ------------------- | --------------------------------------- |
| `malformed_json`    | Request body is not valid JSON          |
| `validation_failed` | Request body failed validation          |
| `internal_error`    | Unexpected server error                 |
| `bad_request`       | Request is invalid, e.g. bad listing ID |
| `not_found`         | Resource not found                      |
| `unauthorized`      | Authentication required                 |
| `forbidden`         | Access denied                           |
| `conflict`          | Resource conflict                       |
| `rate_limited`      | Too many requests                       |

## Makefile Targets

| Target              | Description                                 |
| ------------------- | ------------------------------------------- |
| `make dev_build`    | Build the API binary for development        |
| `make run`          | Build and run the API                       |
| `make prod_build`   | Build the API with production optimizations |
| `make deploy`       | Build for production and run                |
| `make migrate-up`   | Apply all migrations                        |
| `make migrate-down` | Roll back the last migration                |

## Middleware

The server applies a request ID middleware to all routes. If a request includes an `X-Request-Id` header, the middleware keeps it. Otherwise, it generates a new UUID. The value is added to the response headers and to the request context for logging.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
