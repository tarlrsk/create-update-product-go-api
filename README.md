# Create & Update Product API

## Getting Started

### 1. Start PostgreSQL

```bash
docker compose up -d
```

The database is auto-initialized with the migration in `migrations/`.

### 2. Run the Service

```bash
go run main.go
```

The server starts at **http://localhost:8080**.

### Environment Variables

| Variable       | Default                                                              | Description               |
|----------------|----------------------------------------------------------------------|---------------------------|
| `SERVER_PORT`  | `8080`                                                               | HTTP server port          |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/products?sslmode=disable` | PostgreSQL connection URL |

### API Documentation (Swagger)

Open in browser: **http://localhost:8080/api-docs/index.html**

## Testing

### Run Unit Tests (skip integration)

```bash
go test ./internal/... -short
```

### Run All Tests (requires Docker)

Integration tests use **testcontainers-go** to automatically start a PostgreSQL container. Docker must be running.

```bash
go test ./internal/...
```

### Run with Coverage

```bash
go test ./internal/... -cover
```