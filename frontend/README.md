# Uptor Frontend

Production-oriented Next.js dashboard for the [Uptor](https://github.com/pyd-07/Uptor) uptime monitoring API. The UI is built around the existing Go backend contracts in `internals/dto` and `internals/models` — not a generic template layer on top of invented endpoints.

## Stack

- **Next.js 15** (App Router)
- **TypeScript**
- **Tailwind CSS v4**
- **shadcn/ui**-style primitives (source in `components/ui/`)
- **TanStack Query** for server state
- **Recharts** for monitor latency charts
- **React Hook Form + Zod** for forms

Zustand is intentionally omitted. Auth and active-organization context live in a small React context; remote data uses TanStack Query.

## Quick start

### With Docker (repo root)

```bash
cp .env.example .env
docker compose up --build
```

See [docs/docker.md](../docs/docker.md). Frontend: http://localhost:3000 — API: http://localhost:8080.

### Native frontend only

```bash
cd frontend
cp .env.example .env.local
npm install
npm run dev
```

Open [http://localhost:3000](http://localhost:3000). The app expects the Go API at `http://localhost:8080` (see repo root `.env` / `cmd/api`).

### Environment

| Variable | Default | Purpose |
| --- | --- | --- |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080` | Go API base URL |

## Backend alignment

The frontend only calls routes registered in `internals/routes/routes.go`:

| Method | Path | Used by |
| --- | --- | --- |
| POST | `/auth/signup` | Sign up |
| POST | `/auth/signin` | Sign in |
| GET | `/organizations` | Org switcher, org list |
| POST | `/organizations` | Create organization |
| GET | `/organizations/:orgID/monitors` | Dashboard, monitors |
| POST | `/organizations/:orgID/monitors` | Create monitor |
| DELETE | `/organizations/:orgID/monitors/:monitorID` | Delete monitor |
| GET | `/organizations/:orgID/monitor-checks` | Charts, incidents, history |

JWT is sent as `Authorization: Bearer <token>` on protected routes.

**Not yet exposed by the API (documented gaps):**

- List/get monitor alerts and email alert delivery — incidents are **derived client-side** from check status transitions until alert routes exist.
- Single-monitor GET — detail pages resolve monitors from the list response.
- Organization role in list response — owner is inferred from `owner_id`; other roles default to `member` for UI gating.

See [docs/architecture.md](./docs/architecture.md) and [CONTRIBUTING.md](./CONTRIBUTING.md) for conventions.

## Project layout

```
frontend/
├── app/                 # Routes (auth + app route groups)
├── components/          # Shared UI and layout
├── features/            # Feature modules (auth, dashboard, monitors, …)
├── hooks/               # TanStack Query hooks
├── services/            # Typed API clients
├── providers/           # Auth + Query providers
├── lib/                 # Utilities, permissions, metrics
├── types/               # API types mirroring Go models
└── docs/                # Architecture deep-dive
```

## Scripts

| Command | Description |
| --- | --- |
| `npm run dev` | Development server (Turbopack) |
| `npm run build` | Production build |
| `npm run start` | Run production build |
| `npm run lint` | ESLint |
| `npm run typecheck` | `tsc --noEmit` |

## Design direction

Dark-first operational UI inspired by Better Stack, Railway, and Linear: restrained color, strong typography, clear status semantics (`up` / `down` / `unknown`), and explicit loading/error/empty states — without glassmorphism or dashboard clutter.
