# Phase 2 — Backend Foundation

## Architecture overview

```
backend/
  cmd/server/          # process entrypoint
  internal/config/     # env-based configuration + validation
  internal/logger/     # structured JSON logging (slog)
  internal/database/   # pgx pool, embedded SQL migrations
  internal/models/     # domain types
  internal/repository/ # parameterized SQL access
  internal/middleware/ # request ID, CORS, auth, limits, headers
  internal/api/        # HTTP handlers + JSON envelope
  migrations/          # source-of-truth SQL (also embedded for runtime)
  Dockerfile
  docker-compose.yml
  .env.example
```

The Flutter app keeps Phase 1 demo data and offline UX. A new `lib/core/api/` client can talk to the Go API when `MAILMESH_API_BASE` is set; otherwise the app stays in demo mode.

## Backend setup

```bash
cd backend
cp .env.example .env
# edit DATABASE_URL and optional DEV_API_TOKEN

# With Docker (recommended for local Postgres + API):
docker compose up --build

# Or run API against an existing Postgres:
export $(grep -v '^#' .env | xargs)
go run ./cmd/server
```

## Database

PostgreSQL 16+. Migrations run automatically on API startup.

### Tables

| Table | Purpose |
|-------|---------|
| `users` | Account identity (UUID) |
| `user_preferences` | Theme, language, notifications, timezone |
| `email_accounts` | Provider metadata only (gmail/outlook/yahoo/imap/demo) |
| `sync_state` | Future sync cursor/status per account |
| `sessions` | Opaque session tokens stored as SHA-256 hashes |
| `schema_migrations` | Applied migration versions |

**Not stored in Phase 2:** email bodies, OAuth tokens, provider passwords.

### Reversible migrations

- `migrations/001_init.up.sql` / `001_init.down.sql`

## Environment variables

See `backend/.env.example`.

| Variable | Required | Notes |
|----------|----------|-------|
| `DATABASE_URL` | yes | Postgres connection string |
| `HTTP_ADDR` | no | default `:8080` |
| `APP_ENV` | no | `development` / `test` / `production` |
| `DEV_API_TOKEN` | no | Dev-only bearer; **forbidden when APP_ENV=production** |
| `CORS_ORIGINS` | no | Comma list; supports `http://localhost:*` |

## API

Base URL example: `http://localhost:8080`

### Public

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Liveness |
| GET | `/ready` | Readiness (DB ping) |
| GET | `/api/v1/version` | API version / phase |

### Authenticated (`Authorization: Bearer <token>`)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/me` | Current user |
| GET | `/api/v1/accounts` | Connected account **metadata** (empty until a later phase) |
| GET | `/api/v1/preferences` | User preferences |
| PUT | `/api/v1/preferences` | Partial preference update |

Error envelope:

```json
{ "error": { "code": "unauthorized", "message": "..." } }
```

### Auth foundation (Phase 2)

1. **Session tokens** — random bearer tokens hashed with SHA-256 in `sessions`.
2. **Dev bootstrap token** — if `DEV_API_TOKEN` is set and `APP_ENV != production`, that exact bearer value authenticates as a bootstrap user (`dev@mailmesh.local`). This is for local development only and is rejected in production config validation.

No OAuth or provider login in this phase.

## Security decisions

- Secrets only via environment variables; `.env` is gitignored.
- Parameterized SQL (pgx).
- Request body size limit.
- Security headers: `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Cache-Control: no-store`.
- CORS allowlist.
- No sensitive token values in logs.
- Graceful shutdown with timeout.
- Preferences input validation.

## Flutter integration

```bash
flutter run --dart-define=MAILMESH_API_BASE=http://localhost:8080 \
            --dart-define=MAILMESH_DEV_TOKEN=change-me-dev-only
```

Without defines, the app behaves exactly as Phase 1 (demo data only).

## Testing

```bash
cd backend
go test ./... -count=1
gofmt -l .
go vet ./...
go build -o /tmp/mailmesh-api ./cmd/server
```

Unit tests cover config validation, health/ready/version handlers, preference validation, and token hashing.

Database integration tests require a live Postgres (`DATABASE_URL`). They are not forced when Postgres is unavailable.

## Known limitations

- No real user registration/login UI.
- No provider OAuth or email sync.
- Dev token is a temporary bridge, not a product auth system.
- Docker is optional; not required for Flutter development.
- API client is prepared but not wired into every screen (demo remains default).

## Future integration points

- Replace dev token with real session issuance after OAuth or email magic-link.
- Populate `email_accounts` + `sync_state` from provider adapters.
- External secret store referenced by `email_accounts.secrets_ref`.
- Webhooks / background workers for sync (later phases).
