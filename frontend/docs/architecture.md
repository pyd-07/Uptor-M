# Frontend architecture

This document explains how the Uptor frontend is organized, how it talks to the Go API, and the reasoning behind major decisions.

## Goals

1. **Operational clarity** — engineers should see monitor health, latency, and incidents quickly.
2. **Contract fidelity** — TypeScript types and service methods mirror `internals/dto` and `internals/models`.
3. **Maintainability** — feature modules stay small; no god components or duplicate fetch logic.
4. **Honest gaps** — when the API does not expose data (alerts), the UI says so instead of faking it.

## Layered architecture

```
┌─────────────────────────────────────────────┐
│  app/ (routes, layouts, route groups)       │
├─────────────────────────────────────────────┤
│  features/ (screens, forms, feature UI)    │
├─────────────────────────────────────────────┤
│  hooks/ (TanStack Query + composition)       │
├─────────────────────────────────────────────┤
│  services/ (HTTP clients, no React)        │
├─────────────────────────────────────────────┤
│  types/ + lib/ (DTOs, pure helpers)         │
└─────────────────────────────────────────────┘
         │ fetch + Bearer JWT
         ▼
   Go API (Gin) :8080
```

### Route groups

| Group | Path prefix | Layout |
| --- | --- | --- |
| Auth | `/sign-in`, `/sign-up` | Centered card, no sidebar |
| App | `/dashboard`, `/monitors`, … | `AppShell` with sidebar |

`app/page.tsx` redirects to `/dashboard`. Unauthenticated users hitting app routes are redirected client-side once `AuthProvider` hydrates from `localStorage`.

### API integration (`services/api-client.ts`)

- Base URL from `NEXT_PUBLIC_API_URL`
- JSON body + `Content-Type: application/json`
- Optional `Authorization: Bearer` header
- Query params via `URLSearchParams`
- Non-OK responses become `ApiError` with backend message

Resource modules:

- `auth-api.ts` — public signup/signin
- `organizations-api.ts` — org CRUD + members
- `monitors-api.ts` — monitors and checks

**Why no OpenAPI codegen yet?** The API surface is small (13 routes). Hand-maintained types stay easy to diff against Go structs. When routes grow, consider generating from a schema.

### Types (`types/api.ts`)

Types use the same JSON field names as Go struct tags (`created_at`, `organization_id`, `interval_sec`). Status unions match service constants:

- Monitor/check status: `up` | `down` | `unknown`
- Alert type (for future API): `down` | `recovery`

### TanStack Query

Query keys are centralized in hooks:

```ts
organizationKeys.all
monitorKeys.list(orgId)
monitorKeys.checks(orgId, query)
```

Default `staleTime: 30s`. Retries skip `401` to avoid hammering after logout.

Mutations invalidate the smallest relevant key set (e.g. create monitor invalidates list + checks for that org).

### Auth and organization context

**Auth** stores `token` and serialized `user` in `localStorage`. There is no `/users/me` read endpoint yet, so persistence is required for refresh survival.

**Active organization** stores `uptor_active_org_id`. On org list load, if the stored ID is missing or invalid, the first organization is selected.

**Roles** — `OrganizationMemberMiddleware` loads the real role per request on the server, but list organizations does not return it. Frontend uses `inferOrganizationRole()`:

```ts
owner_id === user.id → "owner"
else → "member" (placeholder)
```

Prefer tightening this when the API adds `role` to list responses or a `GET /organizations/:id/me` membership endpoint.

### Derived incidents (`lib/monitor-metrics.ts`)

Because alert tables are written by `MonitorService.RecordCheckResult` but not exposed over HTTP, `deriveIncidentsFromChecks()` walks chronological checks per monitor:

- transition into `down` → incident type `down`
- transition from `down` to `up` → `recovery`

The incidents page labels this derivation explicitly.

### UI system

- **Layout**: `AppSidebar` + top bar with sign out
- **Primitives**: shadcn-style Radix wrappers in `components/ui/`
- **Status**: `MonitorStatusBadge` maps status → semantic badge variant
- **Feedback**: `sonner` toasts for mutations; `QueryErrorState` for query failures

### Charts

`MonitorDetail` uses Recharts `LineChart` on `responseTimeSeries()` — last 48 checks, chronological. Tooltip shows absolute time via `formatDateTime`.

### Styling

Tailwind v4 with CSS variables in `app/globals.css`. Dark palette uses OKLCH neutrals and a single primary hue (~255). Chart colors use `--chart-1` etc.

We avoid:

- page-wide gradients
- glass/blur panels
- crypto-style neon stats

## Reusable component guidelines

| Need | Use |
| --- | --- |
| Page title + actions | `PageHeader` |
| No data | `EmptyState` |
| Query loading | `QueryLoadingSkeleton` |
| Query failure | `QueryErrorState` |
| Monitor/alert status | `MonitorStatusBadge`, `AlertTypeBadge` |
| Modal form | `Dialog` + `react-hook-form` + `zod` |
| Data table | `Table` primitives |

Keep feature components under ~200 lines; extract subcomponents when a file handles chart + table + header.

## Dev workflow

1. Start Postgres + API from repo root (`go run ./cmd/api` with `.env`).
2. Start worker-backed checks (API main starts `UptimeWorker`).
3. Run frontend `npm run dev`.
4. Sign up → create organization → create monitor → wait for checks → view dashboard/detail/incidents.

## Follow-up when backend adds routes

| API addition | Frontend change |
| --- | --- |
| `GET .../alerts` | Replace derived incidents; add `services/alerts-api.ts` |
| `GET .../monitors/:id` | Simplify monitor detail fetch |
| Role on org list | Remove `inferOrganizationRole` guesswork |
| `GET /users/me` | Drop stored user blob; hydrate from API |

## File reference

| Path | Responsibility |
| --- | --- |
| `providers/auth-provider.tsx` | Session + org selection |
| `providers/query-provider.tsx` | QueryClient defaults |
| `hooks/use-active-organization.ts` | Org list + active org + role |
| `hooks/use-monitors.ts` | Monitors and checks queries |
| `features/dashboard/dashboard-overview.tsx` | Landing metrics |
| `features/monitors/monitor-detail.tsx` | Charts + history |
| `features/incidents/incidents-panel.tsx` | Down monitors + derived feed |
