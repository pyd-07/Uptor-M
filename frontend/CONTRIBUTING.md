# Contributing to Uptor Frontend

Thank you for helping build the Uptor dashboard. This guide explains how we structure the frontend, why choices were made, and how to add features without fighting the Go backend.

## Before you code

1. Read `docs/contributor-handbook.md` at the repo root for API behavior.
2. Import `docs/uptor-insomnia.json` or read `docs/endpoint-coverage.md` for the exact route list.
3. Add or update types in `types/api.ts` when backend models/DTOs change — **do not** invent parallel shapes.

## Principles

### Backend-first contracts

The Go API is the source of truth. Service functions in `services/` map 1:1 to HTTP routes. If a field is not in the JSON response, do not display it as fact.

When the backend lacks an endpoint (e.g. alert listing), either:

- wait for the API, or
- derive limited UX with clear labeling (see incidents page), or
- hide the feature.

### Feature folders

Place domain logic under `features/<name>/`:

- UI specific to one product area
- colocated forms and panels
- no API fetch calls inside presentational components — use hooks in `hooks/`

Shared pieces go in `components/` only when used across two or more features.

### State management

| Concern | Location | Why |
| --- | --- | --- |
| JWT + user + active org | `providers/auth-provider.tsx` + `lib/auth-storage.ts` | Small, synchronous, needed before queries run |
| Remote lists and mutations | TanStack Query in `hooks/` | Caching, retries, invalidation |
| Derived metrics | `lib/monitor-metrics.ts` | Pure functions, easy to test |

Avoid Zustand unless you have cross-tab sync or very large client-only state — we have not needed it yet.

### Components

- Use primitives from `components/ui/` (shadcn-style).
- Prefer `flex` + `gap-*` over `space-y-*`.
- Use semantic tokens (`bg-background`, `text-muted-foreground`) — no raw `bg-blue-500`.
- Status UI goes through `MonitorStatusBadge` / `AlertTypeBadge`.
- Loading: `QueryLoadingSkeleton` or `Skeleton`. Errors: `QueryErrorState` with retry.

### Permissions

Role checks use `lib/permissions.ts`. Until `GET /organizations` returns membership roles, we infer:

- `owner` when `user.id === organization.owner_id`
- `member` otherwise (conservative; may hide admin-only actions incorrectly)

Document new inference rules if the API still omits roles.

### API errors

Throw and catch `ApiError` from `lib/api-error.ts`. Surface `error.message` from the backend `{"error":"..."}` body in toasts and query error states.

## Adding a new screen

1. Add types in `types/api.ts` if needed.
2. Add `services/<resource>-api.ts` function(s).
3. Add `hooks/use-<resource>.ts` with query keys and invalidation.
4. Build `features/<resource>/<panel>.tsx`.
5. Wire `app/(app)/<route>/page.tsx`.
6. Add sidebar link in `components/layout/app-sidebar.tsx` if top-level.

## Styling and UX

- Default theme is dark (`className="dark"` on `<html>`).
- Page titles use `PageHeader`.
- Empty lists use `EmptyState`.
- Charts: Recharts inside a bounded-height `CardContent` container.
- Do not add heavy animation or gradient hero sections.

## Development workflow

```bash
cd frontend
npm install
npm run dev
```

Run before opening a PR:

```bash
npm run typecheck
npm run lint
npm run build
```

## Documentation updates

When you change architecture or API assumptions, update:

- `README.md` — quick start and env vars
- `docs/architecture.md` — deeper design notes
- This file — contributor workflows

## AI agents

If you are an automated agent: read `docs/architecture.md`, `types/api.ts`, and `internals/routes/routes.go` before generating UI. Never add fetch calls to routes that are not registered in `routes.go`.
