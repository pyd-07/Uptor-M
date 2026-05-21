# Docker local development

Run Postgres, the Go API, and the Next.js dashboard with one command. The setup targets **contributor experience** first: hot reload, persistent data, and a layout that can grow into staging/production images without redesign.

## Prerequisites

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) (or Docker Engine + Compose v2)
- Git clone of this repository

## One-command startup

```bash
cp .env.example .env
docker compose up --build
```

First boot creates the Postgres volume and applies SQL from `internals/migrations/` via `infra/docker/postgres/init/01-run-migrations.sh`.

| Service  | Container name   | Host URL / port |
| -------- | ---------------- | --------------- |
| Frontend | `uptor-frontend` | http://localhost:3000 |
| API      | `uptor-backend`  | http://localhost:8080 |
| Postgres | `uptor-postgres` | `localhost:5432` |

Health: API `GET http://localhost:8080/ping`, frontend home page.

## Architecture

```mermaid
flowchart LR
  Browser["Browser on host"]
  FE["frontend :3000"]
  BE["backend :8080"]
  PG["postgres :5432"]

  Browser -->|"HTTP (NEXT_PUBLIC_API_URL)"| BE
  Browser --> FE
  FE -.->|"no server-side proxy; browser calls API"| BE
  BE -->|"DATABASE_URL"| PG
```

### Service communication

| From | To | How |
| ---- | -- | --- |
| **Browser** | **Frontend** | `http://localhost:3000` — Next.js dev server (HMR). |
| **Browser** | **API** | `http://localhost:8080` — set via `NEXT_PUBLIC_API_URL`. The browser runs on your machine, so use the **published host port**, not the Docker service name `backend`. |
| **API container** | **Postgres** | `postgres:5432` — Docker DNS; compose sets `DATABASE_URL` for you. |
| **Workers** | **Postgres** | Same process as the API (`cmd/api` starts uptime + email workers). No separate compose service. |

### Hot reload

| Layer | Tool | What reloads |
| ----- | ---- | ------------ |
| API | [Air](https://github.com/air-verse/air) (`.air.toml`) | Go files under repo root (excludes `frontend/`, `infra/`, `tmp/`). |
| Frontend | `next dev --turbopack` | React/TS under `frontend/` via bind mount. |
| Postgres | N/A | Schema changes need a migration file + `infra/scripts/migrate.sh` or DB reset. |

## Environment setup

1. Copy the example file (secrets stay local):

   ```bash
   cp .env.example .env
   ```

2. Adjust values in `.env` if needed. **Do not commit `.env`** (it is gitignored).

3. For Docker dev, prefer the **local Postgres** values in `.env.example`. If your `.env` also contains a hosted `DATABASE_URL`, compose still overrides `DATABASE_URL` inside `backend` to use the `postgres` service.

   Variables (see `.env.example` for defaults):

   | Variable | Purpose |
   | -------- | ------- |
   | `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_PORT` | Database identity and host port mapping. |
   | `DATABASE_URL` | Used when running Go **on the host**; compose overrides this inside `backend` to use hostname `postgres`. |
   | `JWT_SECRET` | JWT signing (required for auth). |
   | `API_PORT` | Host port for the API (default `8080`). |
   | `APP_ENV`, `GIN_MODE`, `LOG_LEVEL` | Logging and Gin mode. |
   | `RESEND_*`, `ALERT_EMAIL_FROM` | Optional email worker; leave empty to disable. |
   | `FRONTEND_PORT` | Host port for Next.js (default `3000`). |
   | `NEXT_PUBLIC_API_URL` | Browser-visible API base URL (default `http://localhost:8080`). |
   | `WATCHPACK_POLLING`, `CHOKIDAR_USEPOLLING` | File watching in Docker (helpful on Windows). |

## Local dev workflows

### Full stack in Docker (recommended for onboarding)

```bash
docker compose up --build
```

Edit Go files at the repo root or frontend files under `frontend/`; containers reload automatically.

### Hybrid: database in Docker, API on host

```bash
docker compose up -d postgres
cp .env.example .env
# Ensure DATABASE_URL uses localhost:5432 (see .env.example)
go run ./cmd/api
```

Run the frontend natively:

```bash
cd frontend && npm install && npm run dev
```

### Hybrid: only Postgres

Useful for Insomnia or `go test` against a real database:

```bash
docker compose up -d postgres
```

### Re-run migrations (existing volume)

Init scripts run **only on first volume creation**. After adding a new `*.up.sql` file:

```bash
infra/scripts/migrate.sh
```

On Windows Git Bash or WSL, or use the equivalent `docker compose exec` loop from the script.

### Reset database completely

```bash
infra/scripts/reset-db.sh
# or: docker compose down -v && docker compose up -d postgres
```

## Common commands

```bash
# Start / stop
docker compose up
docker compose up -d
docker compose down
docker compose down -v          # also removes postgres_data volume

# Logs
docker compose logs -f
docker compose logs -f backend
docker compose logs -f frontend

# Rebuild after Dockerfile changes
docker compose build --no-cache backend
docker compose up --build

# Shell inside a service
docker compose exec backend sh
docker compose exec postgres psql -U uptor -d uptor

# Validate compose file
docker compose config

# API tests on host (Postgres in Docker)
docker compose up -d postgres
go test ./...
```

## Troubleshooting

### `DATABASE_URL` / connection refused

- **Inside Docker**: backend must use host `postgres`, not `localhost`. Compose sets this automatically.
- **On host**: use `localhost` and the mapped `POSTGRES_PORT` from `.env`.

### Migrations missing / empty tables

- Migrations run once when the volume is first created. If you started Postgres before migrations existed, run `infra/scripts/migrate.sh` or reset with `docker compose down -v`.

### Frontend cannot reach API (CORS)

The API enables CORS for origins listed in `CORS_ALLOWED_ORIGINS` (defaults include `http://localhost:3000`). If you run the frontend on another host or port, add that origin to `.env` and restart the backend. For production, set explicit origins instead of `*`.

### Slow or missing HMR on Windows

- Keep `WATCHPACK_POLLING=true` and `CHOKIDAR_USEPOLLING=true` in `.env` (defaults in `.env.example`).
- Prefer WSL2-backed Docker Desktop when possible.
- `frontend_node_modules` is a named volume so bind mounts do not sync `node_modules` from the host.

### Air not rebuilding

- Confirm the backend container is running: `docker compose logs backend`.
- Check that edited files are not under excluded dirs (`frontend`, `infra`, `tmp`) in `.air.toml`.

### Port already in use

Change `API_PORT`, `FRONTEND_PORT`, or `POSTGRES_PORT` in `.env`.

### Email / monitor workers

- **Uptime worker** and **email worker** run inside the `backend` container (same as `go run ./cmd/api`). No extra compose services.
- Email worker stays off until `RESEND_API_KEY` and a from-address are set; see API logs for `email worker disabled`.

## Production orientation (later)

This compose file is **development-only**. For production:

- Add multi-stage `backend.Dockerfile` / `frontend.Dockerfile` targets (distroless or alpine runtime, no Air).
- Run migrations as a deploy job, not only on Postgres init.
- Use secrets management instead of `.env` on servers.
- Keep the same service names (`backend`, `frontend`, `postgres`) for CI/CD parity.

## AI / agent quick reference

- Entrypoint: `cmd/api/main.go`
- Compose: root `docker-compose.yml`
- Dev Dockerfiles: `infra/docker/`
- Migrations: `internals/migrations/*.up.sql`
- Env template: `.env.example` (copy to `.env`)
- Workers: embedded in API process, not separate containers
