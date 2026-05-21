# Uptor Contributor Handbook

This handbook is the quick orientation for contributors. It explains how the API is wired, how requests move through the codebase, and how to use the existing tools without having to rediscover the flow from scratch.

## Project Shape

Uptor is a Go API for uptime monitoring. The current backend covers:

- user signup and signin with JWT authentication
- organization ownership and membership
- organization-scoped monitors
- monitor check history
- role-based access for organization actions

The code is intentionally layered:

| Area | Path | Purpose |
| --- | --- | --- |
| Entrypoint | `cmd/api/main.go` | Loads `.env`, opens Postgres, creates the Gin router, registers routes, starts port `8080`. |
| Routes | `internals/routes/routes.go` | Wires repositories, services, controllers, middleware, and endpoint paths. |
| Controllers | `internals/controllers/` | Bind JSON/query input, call services, return HTTP responses. |
| Services | `internals/services/` | Business rules, defaults, transactions, and cross-repository behavior. |
| Repositories | `internals/repositories/` | SQL access and database error mapping. |
| Workers | `internals/workers/` | Background jobs that call services and keep long-running process logic out of controllers and repositories. |
| Middleware | `internals/middleware/` | JWT auth, organization membership loading, and role checks. |
| DTOs | `internals/dto/` | Request payloads, query params, and shared response shapes. |
| Models | `internals/models/` | Database-backed domain structs and JSON output fields. |
| Migrations | `internals/migrations/` | Postgres schema changes. |
| API docs/tools | `docs/` | Endpoint coverage and Insomnia collection. |

## Runtime Flow

The server starts in `cmd/api/main.go`:

1. Loads `.env` with `godotenv.Load()`.
2. Creates a root context that is cancelled on `SIGINT` or `SIGTERM`.
3. Opens a Postgres pool from `DATABASE_URL`.
4. Creates a default Gin router.
5. Calls `routes.SetupRoutes(router, db)`.
6. Builds the uptime worker dependencies and starts `workers.UptimeWorker` in a goroutine.
7. Runs the API on `:8080` through `http.Server`.
8. On shutdown, cancels in-flight worker checks, gracefully shuts down the HTTP server, waits for the worker to stop, and then closes the database pool.

Route setup builds the dependency graph once:

1. Repositories receive the shared `pgxpool.Pool`.
2. Services receive the repositories they need.
3. Controllers receive services.
4. Middleware is attached around protected route groups.

This means most feature work should follow the same path:

`route -> middleware -> controller -> service -> repository -> database`

Background work follows the same separation of concerns without HTTP-specific layers:

`worker -> service -> repository -> database`

Workers should live in `internals/workers/`, should not contain SQL, and should not bypass services for business writes.

## Authentication Flow

Auth endpoints are public:

- `POST /auth/signup`
- `POST /auth/signin`

Both return:

```json
{
  "token": "jwt",
  "user": {}
}
```

Protected endpoints require:

```http
Authorization: Bearer <token>
```

`AuthMiddleware` parses the bearer token, validates the JWT, and stores the user ID in the Gin context. Controllers and downstream middleware read the current user through helpers in `internals/middleware/context.go`.

## Organization Flow

Organizations are the ownership boundary for monitors.

When a user creates an organization with `POST /organizations`, `OrganizationService.Create` runs a transaction:

1. Insert the organization.
2. Add the creator as an `owner` member.
3. Commit both writes together.

Routes under `/organizations/:orgID` use `OrganizationMemberMiddleware`. That middleware:

1. Reads `orgID` from the path.
2. Reads the authenticated user ID from context.
3. Loads the user's organization membership.
4. Stores `organizationID` and `organizationRole` in context.

Role-protected routes then use `RequireOrganizationRole(...)`.

Current roles are:

- `owner`
- `admin`
- `member`
- `viewer`

Important role rules:

- Deleting an organization requires `owner`.
- Adding members requires `owner` or `admin`.
- Creating monitors requires `owner`, `admin`, or `member`.
- Deleting monitors requires `owner` or `admin`.
- Listing monitors and monitor checks requires membership.

## Monitor Flow

Monitors belong to organizations.

`POST /organizations/:orgID/monitors` creates a monitor using the organization ID already loaded by middleware. Defaults are applied in `MonitorService`:

| Field | Default |
| --- | --- |
| `interval_sec` | `300` |
| `timeout_ms` | `5000` |
| list monitor `limit` | `50` |
| list check `limit` | `100` |

Monitor checks are read through:

```http
GET /organizations/:orgID/monitor-checks?monitor_id=<optional>&limit=100&offset=0
```

If `monitor_id` is present, the service first verifies that monitor belongs to the current organization.

Each persisted monitor check includes:

- `status`: `up`, `down`, or `unknown`
- `status_code`: HTTP response status code, or `0` when no response was received
- `response_time_ms`: measured request duration
- `error_message`: network or status error details when the check is down
- `checked_at`: timestamp recorded for the check

## Uptime Worker Flow

`UptimeWorker` runs from `cmd/api/main.go` and keeps monitor polling inside `internals/workers/`.

The worker:

1. Loads active monitors through `MonitorService.ListActiveForChecking`.
2. Uses an in-memory scheduler to respect each monitor's `interval_sec`.
3. Runs due monitors concurrently with a small fixed concurrency limit.
4. Uses one shared `http.Client` for all checks instead of creating a client per request.
5. Applies each monitor's `timeout_ms` with `context.WithTimeout`.
6. Treats `2xx` and `3xx` responses as `up`.
7. Treats network failures, timeouts, `4xx`, and `5xx` responses as `down`.
8. Persists the result through `MonitorService.RecordCheckResult`.
9. Stops when the root application context is cancelled.

The service records check results in a transaction. It inserts the `monitor_checks` row and updates the monitor's current `status` and `status_code` together, so history and current state do not drift apart.

Keep worker responsibilities narrow:

- Workers own scheduling, concurrency, HTTP execution, cancellation, and logging.
- Services own business decisions and transactional persistence.
- Repositories own SQL only.
- Controllers stay focused on request binding and HTTP responses.

## Database Flow

The migrations define this core schema:

- `users`
- `organizations`
- `organization_members`
- `monitors`
- `monitor_checks`

The first migration enables `pgcrypto` so UUID primary keys can use `gen_random_uuid()`.

`monitor_checks.status` is constrained to `up`, `down`, or `unknown`. The worker writes explicit check status, while `monitors.status` stores the latest known state for fast monitor list responses.

Repository methods should return domain errors through `mapRepositoryError` where possible:

- `pgx.ErrNoRows` maps to `utils.ErrNotFound`.
- unique constraint violations map to `utils.ErrConflict`.

Controllers should not expose raw repository errors directly. Use `respondError` so API errors stay consistent.

## Local Setup

### Docker (full stack)

For Postgres + API (Air hot reload) + Next.js in one command, see **[docs/docker.md](docker.md)**. Quick start from the repo root:

```sh
cp .env.example .env
docker compose up --build
```

Uptime and email workers run inside the API container (same as `go run ./cmd/api`); no separate worker service.

### Native Go API

Required environment variables:

```env
DATABASE_URL=postgres://user:password@localhost:5432/uptor?sslmode=disable
JWT_SECRET=replace-me
```

Run the API:

```sh
go run ./cmd/api
```

Run compile/tests:

```sh
go test ./...
```

There is no migration runner wired into the app entrypoint. Apply SQL files from `internals/migrations/` with your preferred Postgres migration tool, keeping the numbered order.

## API Testing With Insomnia

Import:

```text
docs/uptor-insomnia.json
```

The collection has a base environment with:

- `base_url`
- `auth_token`
- `org_id`
- `monitor_id`
- `member_user_id`

The collection is set up to reduce manual copy-paste:

- signup stores `auth_token` from `token`
- signin stores `auth_token` from `token`
- organization list/create stores `org_id`
- monitor list/create stores `monitor_id`
- protected routes use `Authorization: Bearer {{ _.auth_token }}`
- organization routes use `{{ _.org_id }}`
- monitor routes use `{{ _.monitor_id }}`
- monitor checks include `monitor_id={{ _.monitor_id }}` as a query parameter

Recommended manual test flow:

1. Run `POST /auth/signup` or `POST /auth/signin`.
2. Run `POST /organizations`.
3. Run `POST /organizations/:orgID/monitors`.
4. Use list, delete, and monitor-check endpoints as needed.

Running list endpoints can also seed IDs from existing records because they store the first returned organization or monitor ID.

## Adding An Endpoint

Use this checklist for new API work:

1. Add or update the database migration if schema changes are needed.
2. Add model fields if the database shape changes.
3. Add DTOs for request body or query validation.
4. Add repository methods for SQL access.
5. Add service logic for defaults, transactions, and permission-independent business rules.
6. Add controller methods for binding and HTTP responses.
7. Register the route in `internals/routes/routes.go`.
8. Attach auth, membership, and role middleware at the narrowest route group that matches the behavior.
9. Update `docs/endpoint-coverage.md`.
10. Update `docs/uptor-insomnia.json`.
11. Run `go test ./...`.

## Contribution Conventions

Keep responsibilities separated:

- Controllers bind and respond.
- Services decide behavior.
- Repositories own SQL.
- Workers run background process logic and call services for business operations.
- Middleware loads reusable request context and enforces access checks.
- DTOs describe external input.
- Models describe persisted domain data.

Prefer small, explicit changes. If a route needs organization access, reuse the organization middleware instead of checking membership inside each controller. If a handler needs a user ID, read it from middleware context instead of reparsing tokens.

When adding validation, prefer Gin binding tags on DTOs for request shape checks. Put cross-record or database-dependent validation in services.

When adding SQL, keep UUID ownership boundaries explicit. Organization-scoped operations should include `organization_id` in the query condition so one organization cannot affect another organization's data.

## Current Gaps To Know

- Migrations exist as SQL files, but the API does not run them automatically.
- There are no dedicated tests in the current tree; start with focused service or repository tests when changing behavior.
- The server port is hardcoded to `8080`.
