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
4. `internal/service` and `internal/http` are wired together.
5. The HTTP server starts serving requests.