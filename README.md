# snip — a URL shortener

A small full-stack URL shortener: paste a long URL, get a short code back, and
every visit to the short link redirects to the original while counting clicks.

## Tech stack

| Layer    | Tech                                      |
| -------- | ----------------------------------------- |
| Frontend | Vite, React 19, TypeScript                |
| Backend  | Go, Gin (HTTP), GORM (ORM), Zap (logging) |
| Database | PostgreSQL                                |

## Setup

### Prerequisites

- Go 1.25+
- Node 18+

### Backend

```bash
cd server
cp .env.example .env        # then fill in your Postgres credentials
go run ./cmd/server         # starts on :8080, auto-migrates the schema
```

### Frontend

```bash
cd client
yarn install
yarn dev                 # starts on :5173
```

> Backend internals (layered architecture, data model, full API) live in
> [`server/README.md`](server/README.md).

## Design

Two distinct flows: **creating** a short link (via the React app) and **using**
a short link (anyone hitting the short URL in their browser).

```
                          ┌────────────────────────────────┐
                          │            Client.             │
                          └───────────────┬────────────────┘
                                          │  POST /api/v1/urls { url }
                                          │  GET  /api/v1/urls
                                          │  DELETE /api/v1/urls/:short
                                          ▼
   browser visits                ┌─────────────────────────────┐
   http://localhost:8080/abc123  │                             |
                                 |    Go API (server/)         │
   ───────────────────────────▶  │                             │
        302 redirect             │                             │
   ◀───────────────────────────  │  Gin router                 │
                                 │   ├─ GET /:short → redirect │
                                 │   └─ /api/v1/urls → CRUD    │
                                 └───────────────┬─────────────┘
                                                 │ GORM
                                                 ▼
                                       ┌────────────────────┐
                                       │     PostgreSQL      │
                                       │   urls table        │
                                       └────────────────────┘
```

### 1. Shortening a URL

```
User → React form → POST /api/v1/urls {"url": "https://..."}
     → API validates the body (must be a valid URL)
     → generates a random 7-char code [a-zA-Z0-9]
     → stores {original, short} in Postgres
     → returns { short: "abc123", original, clicks: 0 }
```

The short code is a random 7-character string from a 62-character alphabet
(`62^7 ≈ 3.5 trillion` combinations). The `short` column is unique; on the rare
collision the backend regenerates and retries, so it stays invisible to the user.

### 2. Resolving a short link

```
Browser → GET http://localhost:8080/abc123
        → backend looks up the code, increments its click count
        → 302 redirect to the original URL
```

A **302 (temporary)** redirect is used rather than 301 on purpose: browsers cache
301s aggressively and would stop hitting the server, which would break click
counting. 302 keeps every visit flowing through the API.
