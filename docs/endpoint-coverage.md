# Uptor Endpoint Coverage

Insomnia export: `docs/uptor-insomnia.json`

Contributor orientation: `docs/contributor-handbook.md`

Import the file into Insomnia and set these environment variables:

- `base_url`: API base URL, default `http://localhost:8080`
- `auth_token`: JWT returned by `/auth/signup` or `/auth/signin`; stored automatically by the Insomnia collection
- `org_id`: organization ID returned by organization list/create requests; stored automatically by the Insomnia collection
- `monitor_id`: monitor ID returned by monitor list/create requests; stored automatically by the Insomnia collection
- `member_user_id`: existing user ID to add with `POST /organizations/:orgID/members`

| Covered | Method | Path | Auth | Notes |
| --- | --- | --- | --- | --- |
| Yes | GET | `/` | No | Root health check |
| Yes | GET | `/ping` | No | Ping health check |
| Yes | POST | `/auth/signup` | No | Creates user and returns JWT |
| Yes | POST | `/auth/signin` | No | Returns JWT |
| Yes | DELETE | `/users/me` | Yes | Destructive; run last |
| Yes | GET | `/organizations` | Yes | Lists memberships |
| Yes | POST | `/organizations` | Yes | Creates org and owner membership |
| Yes | DELETE | `/organizations/:orgID` | Yes | Owner role required |
| Yes | POST | `/organizations/:orgID/members` | Yes | Owner/admin role required |
| Yes | GET | `/organizations/:orgID/monitors` | Yes | Membership required; supports `limit`, `offset` |
| Yes | POST | `/organizations/:orgID/monitors` | Yes | Owner/admin/member role required |
| Yes | DELETE | `/organizations/:orgID/monitors/:monitorID` | Yes | Owner/admin role required |
| Yes | GET | `/organizations/:orgID/monitor-checks` | Yes | Membership required; supports `monitor_id`, `limit`, `offset` |

Endpoint coverage: 13/13 currently registered routes.
