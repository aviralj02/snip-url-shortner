# CLAUDE.md — snip URL Shortener

## Project overview

snip is a full-stack URL shortener with JWT authentication. Users register,
log in, and manage their own shortened links. Every short link is public (no
auth needed to follow it); management (create, list, delete) is private.

---

## Tech stack

| Layer    | Tech                                                       |
| -------- | ---------------------------------------------------------- |
| Frontend | Vite 8, React 19, TypeScript, React Router v7              |
| Backend  | Go 1.26, Gin (HTTP), GORM (ORM), Zap (logging)            |
| Auth     | JWT HS256 stored in **HttpOnly cookie**, bcrypt passwords  |
| Database | PostgreSQL (Neon in dev/prod)                              |

---

## Repository layout

```
url-shortner/
├── client/          Vite + React frontend
│   └── src/
│       ├── api.ts           Typed fetch wrapper (relative paths via Vite proxy)
│       ├── context/         React contexts — auth state lives here
│       ├── components/      Shared UI components and route guards
│       ├── pages/           One file per route/screen
│       ├── App.tsx          Route definitions
│       └── main.tsx         App entry — providers and router setup
└── server/          Go backend
    ├── cmd/server/  Entry point — wires dependencies, graceful shutdown
    ├── internal/
    │   ├── config/          Env-based config loaded at startup
    │   ├── models/          GORM data models (source of truth for DB schema)
    │   ├── repositories/    Data access layer — the only code that talks to the DB
    │   ├── services/        Business logic — orchestrates repositories, no HTTP
    │   ├── controllers/     HTTP handlers — parse input, call services, shape responses
    │   ├── routes/          Route registration; one file per resource group
    │   ├── middleware/       Cross-cutting concerns: logging, recovery, CORS, auth
    │   ├── database/        DB connection setup and AutoMigrate
    │   └── server/          Gin engine + http.Server lifecycle
    └── pkg/
        ├── logger/          Zap logger setup
        └── response/        Standard JSON response envelope
```

---

## Backend architecture

Requests flow down through strictly separated layers. Each layer depends only
on the one below it — HTTP details never reach services, SQL never reaches
controllers.

```
HTTP request
     │
     ▼
routes/          maps paths to handlers; applies middleware groups
     │
     ▼
middleware/      Auth: reads cookie → validates JWT → sets userID/email in ctx
     │
     ▼
controllers/     parse & validate input; shape HTTP responses
     │
     ▼
services/        business logic (JWT signing, bcrypt, code gen, collision retry)
     │
     ▼
repositories/    all SQL/GORM — the only layer that touches the DB
     │
     ▼
models/ ────────▶ PostgreSQL
```

### Route organisation

Routes are split by resource — one file per group, a top-level `routes.go`
that only wires them together. Each group maps to an API prefix:

| Group   | Prefix         | Auth?    |
| ------- | -------------- | -------- |
| auth    | `/api/v1/auth` | Mixed    |
| urls    | `/api/v1/urls` | Required |
| public  | `/`            | None     |

### Auth flow

1. `POST /register` or `/login` → service hashes/validates credentials, signs
   a JWT → controller writes it as an **HttpOnly + SameSite=Strict cookie**.
   Response body returns only the user object — the raw token never leaves the
   server.
2. Every protected request: `Auth` middleware reads the `token` cookie,
   validates the JWT, and sets `userID`/`email` into the Gin context.
3. Controllers read `c.GetUint("userID")` — no auth logic bleeds into them.
4. `POST /logout` → cookie cleared server-side (`maxAge = -1`).

### Key conventions

- **JSON envelope** — all responses use `{ success, data?, error? }`.
- **Cookie security** — HttpOnly + SameSite=Strict. `Secure` flag is on only
  when `APP_ENV=production`, so local HTTP dev works without HTTPS.
- **Short codes** — 7 random chars from `[a-zA-Z0-9]` (62^7 ≈ 3.5T combos).
  A unique DB index guards against collisions; the service retries up to 5×
  before surfacing an error.
- **302 not 301** — keeps every redirect flowing through the API so click
  counts are never bypassed by browser caching.
- **User-scoped deletes** — `WHERE short = ? AND user_id = ?` so a user can
  never delete another user's link.

### Adding a new resource

1. `models/` — define the GORM struct, add it to `database.AutoMigrate`
2. `repositories/` — data access only (no business logic)
3. `services/` — business logic only (no HTTP)
4. `controllers/` — HTTP binding and response shaping only (no SQL)
5. `routes/` — new `*_routes.go`, registered from `routes.go`
6. `cmd/server/main.go` — wire repo → service → controller

---

## Frontend architecture

### Auth flow

```
App mounts
  └─ AuthProvider: GET /api/v1/auth/me
       ├─ 200 → user set, isLoading = false → App renders routes
       └─ 4xx → user null, isLoading = false → App renders routes → /login
```

`AuthContext` holds `user` and `isLoading`. No tokens, no localStorage — the
HttpOnly cookie is the only auth state. `App.tsx` renders nothing until
`isLoading` is false, preventing a flash of the wrong page on hard refresh.

### API client

All `fetch` calls use relative paths (`/api/v1/...`). Vite proxies these to
`:8080` in dev so the browser sees one origin and the HttpOnly cookie is sent
automatically — no `Authorization` header, no token management in JS.

`VITE_API_BASE` is used only to build the **clickable short link** shown in
the UI, which must point directly to the backend since it issues the redirect.

### Vite proxy (dev only)

```
browser → localhost:5173/api/* → Vite → localhost:8080/api/*
```

In production, put both behind the same domain with a reverse proxy (Nginx,
Caddy, etc.) so the cookie scope matches and `CookieSecure: true` works.

---

## Running locally

```bash
# Backend
cd server
cp .env.example .env    # fill DB credentials and JWT_SECRET
go run ./cmd/server     # :8080

# Frontend
cd client
npm install
npm run dev             # :5173 — proxies /api to :8080
```

---

## Environment variables

### `server/.env`

| Variable      | Default                   | Notes                                          |
| ------------- | ------------------------- | ---------------------------------------------- |
| `APP_ENV`     | `development`             | `production` enables Secure cookie + Gin release mode |
| `APP_PORT`    | `8080`                    |                                                |
| `JWT_SECRET`  | `change-me-in-production` | Use a long random string in prod               |
| `DB_HOST`     | `localhost`               |                                                |
| `DB_PORT`     | `5432`                    |                                                |
| `DB_USER`     | `postgres`                |                                                |
| `DB_PASSWORD` | _(empty)_                 |                                                |
| `DB_NAME`     | `url_shortner`            |                                                |
| `DB_SSLMODE`  | `disable`                 | Use `require` for Neon / cloud Postgres        |

### `client/.env`

| Variable        | Default                 | Notes                                              |
| --------------- | ----------------------- | -------------------------------------------------- |
| `VITE_API_BASE` | `http://localhost:8080` | Only used to build the short link display URL      |
