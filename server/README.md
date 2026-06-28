# Backend — snip API

Go + Gin + GORM REST API for the URL shortener. Follows a layered architecture
(modeled on [go-rest-starter](https://github.com/aviralj02/go-rest-starter)).

## Architecture

Each request flows down through clearly separated layers, where each layer
depends only on the one below it:

```
  HTTP request
       │
       ▼
  routes/         registers endpoints, maps them to controller methods
       │
       ▼
  controllers/    parse & validate input, shape HTTP responses
       │
       ▼
  services/       business logic (code generation, collision retry, click bumps)
       │
       ▼
  repositories/   data access — all GORM/SQL lives here
       │
       ▼
  models/ ──────▶ PostgreSQL (via database/, with AutoMigrate)
```

Why layered? Business rules (services) never touch HTTP details and the database
can be swapped without rewriting controllers. New resources slot in by adding one
file per layer.

### Package responsibilities

| Path                  | Responsibility                                             |
| --------------------- | ---------------------------------------------------------- |
| `cmd/server/main.go`  | Entry point — wires dependencies, runs graceful shutdown   |
| `internal/config`     | Env-based configuration (`.env` via godotenv)              |
| `internal/database`   | GORM connection + `AutoMigrate`                            |
| `internal/models`     | GORM data models                                          |
| `internal/repositories` | Data access layer (all SQL/GORM lives here)             |
| `internal/services`   | Business logic                                             |
| `internal/controllers`| HTTP handlers — validate input, shape responses           |
| `internal/routes`     | Route registration                                        |
| `internal/middleware` | Request logging, panic recovery, CORS                     |
| `internal/server`     | Builds the Gin engine and `http.Server`, start/shutdown    |
| `pkg/logger`          | Structured logging (Zap)                                   |
| `pkg/response`        | Consistent JSON envelope (`{ success, data, error }`)      |

## Data model

```go
type URL struct {
    ID        uint
    Original  string   // the long URL
    Short     string   // unique 7-char code
    Clicks    int64    // incremented on every redirect
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt // soft delete
}
```

The `Short` column has a **unique index**. Short codes are random 7-char strings
from a 62-char alphabet (`62^7 ≈ 3.5 trillion` combinations). On the rare
collision the insert fails against the unique index; the service catches
`gorm.ErrDuplicatedKey`, regenerates, and retries (up to 5 times) so collisions
are invisible to callers.

## API

| Method   | Path                  | Purpose                              |
| -------- | --------------------- | ------------------------------------ |
| `GET`    | `/health`             | Health check                         |
| `POST`   | `/api/v1/urls`        | Create a short URL (`{ "url": ... }`)|
| `GET`    | `/api/v1/urls`        | List all short URLs                  |
| `DELETE` | `/api/v1/urls/:short` | Delete a short URL                   |
| `GET`    | `/:short`             | Redirect to original (302) + count   |

Redirects use **302 (temporary)** rather than 301 on purpose: browsers cache
301s aggressively and would stop hitting the server, breaking click counting.
302 keeps every visit flowing through the API.

All JSON responses share one envelope:

```json
{ "success": true, "data": { ... } }
{ "success": false, "error": "message" }
```

## Running

```bash
cp .env.example .env        # then fill in your Postgres credentials
createdb url_shortner       # or create the DB however you prefer
go run ./cmd/server         # starts on :8080, auto-migrates the schema
```

Configuration is read from environment variables (see `.env.example`):
`APP_ENV`, `APP_PORT`, and `DB_*` connection settings.
