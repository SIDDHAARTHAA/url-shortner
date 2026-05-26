# URL Shortener API

## Project setup

This repository follows the standard Go layout:

```text
cmd/
internal/
migrations/
docker-compose.yml
go.mod
go.sum
README.md
```

### Folder responsibilities

- `cmd/api/`  
  Runnable entrypoint for the API. It wires dependencies together, loads config, opens services, and starts the HTTP server.

- `internal/config/`  
  Loads environment variables once at startup, validates them, and returns a typed config struct. If config is invalid, startup should fail immediately.

- `internal/db/`  
  Opens and pings PostgreSQL, then returns a ready-to-use `pgx` pool.

- `internal/cache/`  
  Opens and pings Redis, then returns a ready-to-use Redis client.

- `internal/domain/`  
  Application-specific data structures and core types, like `URL`.

- `internal/store/`  
  Persistence layer. This is where SQL lives, usually in repository methods for inserts, lookups, updates, and deletes.

- `internal/service/`  
  Business logic layer. This is where rules, orchestration, and interfaces defined by the consumer will live.

- `internal/http/`  
  HTTP handlers, routing, middleware, request parsing, and response writing.

- `migrations/`  
  SQL migrations for schema changes. These are versioned and applied separately from the app.

### Supporting files

- `docker-compose.yml`  
  Local development services for PostgreSQL and Redis.

- `.env`  
  Local environment variables for development.

- `.gitignore`  
  Keeps local-only files and build artifacts out of git.

### Startup flow

1. `cmd/api/main.go` loads config.
2. `internal/db` opens PostgreSQL.
3. `internal/cache` opens Redis.
4. `internal/store` is created with the database pool.
5. `internal/cache` is wrapped in a URL cache and passed into the service.
6. `internal/service` and `internal/http` are wired together.
7. The HTTP server starts serving requests.

### What each layer does

- `config` loads `.env` once and validates startup settings.
- `db` opens the PostgreSQL pool and pings the database.
- `cache` opens Redis, then provides URL caching and request throttling support.
- `domain` holds shared app types and common URL errors.
- `store` runs SQL queries and maps rows to Go structs.
- `service` owns short-code generation, cache policy, and retry logic.
- `http` handles JSON input/output, route params, redirects, and health checks.
- `http/middleware` applies Redis-backed rate limiting on the write route.

### API endpoints

- `GET /healthz`  
  Returns `{"status":"ok"}`.

- `POST /urls`  
  Body:

  ```json
  {
    "url": "https://example.com"
  }
  ```

  Returns the generated short code and stored URL metadata.

- `GET /{shortCode}`  
  Redirects to the original URL with HTTP 302.

### Local development

Run the supporting services:

```bash
docker compose up -d
```

Apply migrations:

```bash
migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/shortener?sslmode=disable" up
```

Run the API:

```bash
go run ./cmd/api
```

### Example requests

Create a short URL:

```bash
curl -X POST http://localhost:8080/urls \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://example.com"}'
```

Resolve a short URL:

```bash
curl -i http://localhost:8080/abc123
```

### Notes

- `POST /urls` is rate limited through Redis.
- Redis is also used to cache URL lookups, but Postgres remains the source of truth.
- `go test ./...` is used as a compile check while the project is still light on unit tests.
