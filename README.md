# MailMesh

Premium, privacy-focused, AI-powered unified email client for **Android** and **Web**, with a **Go + PostgreSQL** backend foundation.

> **Phase 1** — Flutter UI + Liquid Glass demo (complete)  
> **Phase 2** — Backend foundation: Go API, Postgres, migrations, secure config  
> **Phase 3** — Google/Microsoft OAuth, Gmail + Outlook read, branding icon (this release)

## Features

### Client (Phase 1)
- Liquid Glass design system (dark graphite, translucent surfaces)
- Responsive navigation (mobile + desktop)
- Screens: Welcome, Inbox, Email detail, Compose, AI Assistant, Search, Accounts, Settings
- Offline demo inbox — works without a backend

### Backend (Phase 2)
- Go REST API (`backend/`)
- PostgreSQL schema + auto migrations
- Health / ready / version endpoints
- Authenticated `/me`, `/accounts`, `/preferences`
- Docker Compose for local API + Postgres
- No OAuth, no email sync, no AI inference yet

## Repository layout

```
lib/                 # Flutter app
backend/             # Go API
docs/PHASE1.md
docs/PHASE2.md
.github/workflows/   # Flutter + Go CI
```

## Flutter quick start

```bash
flutter pub get
flutter run -d chrome
flutter build apk --debug
flutter build web --release
```

Optional API connection (demo still works if omitted):

```bash
flutter run --dart-define=MAILMESH_API_BASE=http://localhost:8080 \
            --dart-define=MAILMESH_DEV_TOKEN=change-me-dev-only
```

## Backend quick start

```bash
cd backend
cp .env.example .env
docker compose up --build
# API: http://localhost:8080/health
```

Without Docker, point `DATABASE_URL` at any Postgres 16+ instance and run:

```bash
cd backend
go run ./cmd/server
```

## CI

GitHub Actions runs:

1. Go format, vet, test, build  
2. Flutter analyze, test, web release  
3. Android debug APK  

## Documentation

- [docs/PHASE1.md](docs/PHASE1.md) — UI foundation  
- [docs/PHASE2.md](docs/PHASE2.md) — backend architecture, API, security  
- [docs/PHASE3.md](docs/PHASE3.md) — OAuth, providers, icon, setup  

## License

MIT — see [LICENSE](LICENSE).
