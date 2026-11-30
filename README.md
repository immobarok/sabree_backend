# SABRE Backend

Production Go backend API for **SABRE Construction Planning Intelligence**, built with a modular monolith architecture on **Gin** and **PostgreSQL**.

## Tech Stack

- **Language & HTTP Framework:** Go, [Gin](https://github.com/gin-gonic/gin)
- **Database:** PostgreSQL 16+ (Neon / RDS / self-hosted) via [`pgx/v5`](https://github.com/jackc/pgx) + [`pgvector`](https://github.com/pgvector/pgvector-go)
- **Migrations:** [`goose/v3`](https://github.com/pressly/goose) (embedded Go CLI under `cmd/migrate`)
- **Background Jobs:** [`river`](https://github.com/riverqueue/river) (PostgreSQL-backed queue)
- **Authentication & Security:** Argon2id password hashing (`golang.org/x/crypto/argon2`), SHA-256 hashed session tokens, HttpOnly cookie + Bearer token support, project-level RBAC middleware
- **Email & Reporting:** [Resend](https://github.com/resend/resend-go), [Excelize](https://github.com/qax-os/excelize)
- **Observability & Docs:** Structured logging (`log/slog`) with `X-Request-ID` tracing, Swagger/OpenAPI (`gin-swagger`)

---

## Project Structure

```text
sabree_backend/
├── cmd/
│   ├── api/                        # HTTP API server entry point
│   ├── worker/                     # Standalone River background worker entry point
│   ├── migrate/                    # Goose database migration CLI
│   └── seed/                       # Initial SABRE internal org & admin seeder
│
├── internal/
│   ├── app/                        # Dependency wiring, route mounting & graceful shutdown
│   ├── config/                     # Typed environment configuration
│   ├── server/                     # Versioned Gin router (/api/v1, /api/v2) & HTTP server
│   ├── middleware/                 # Auth, Project RBAC, CORS, structured logger, X-Request-ID
│   ├── modules/                    # Feature/domain modules
│   │   ├── auth/                   # Login, logout, me, invite & accept-invite
│   │   ├── organization/           # Organizations & organization members
│   │   ├── projects/               # Projects, project members & notification preferences
│   │   ├── programme/              # Revisions, WBS, activities, CPM links, Gantt, driving path & movement
│   │   ├── health/                 # Health & DB readiness check
│   │   ├── hello/                  # Smoke test endpoint
│   │   └── user/                   # User domain module
│   ├── infrastructure/             # External adapters (postgres, mailer, queue, excel)
│   ├── jobs/                       # River background job definitions
│   └── shared/                     # apperror, logger, pagination, response, validator
│
├── pkg/
│   ├── security/                   # Argon2id password hashing & cryptographic tokens
│   └── utils/                      # Centralized helpers (env, parse, pgerr, string, uuid)
│
├── migrations/postgres/            # Goose SQL schema migrations
├── docs/                           # Generated Swagger/OpenAPI specs
├── deployments/docker/             # Container & deployment configs
├── scripts/                        # Helper scripts
├── tests/integration/              # Integration & E2E tests
├── .env.example                    # Environment variable template
└── Makefile                        # Common development commands
```

---

## Getting Started

### Prerequisites

- Go 1.24+
- PostgreSQL 16+ (local or [Neon](https://neon.tech))

### 1. Configure Environment

```bash
cp .env.example .env
```

Update `.env` with your `POSTGRES_DSN` (include `sslmode=require` for Neon), `RESEND_API_KEY`, `MAIL_FROM`, `FRONTEND_URL`, and a secure `JWT_SECRET`:

```bash
openssl rand -hex 32
```

### 2. Database Migrations

For a **fresh database**:
```bash
make migrate-up
```

If your schema is **already applied** (e.g., created directly in Neon):
```bash
make migrate-baseline
make migrate-status
```

### 3. Seed Initial Admin Account

Because SABRE uses an invite-only B2B onboarding flow, seed the initial `sabre_internal` organization and staff admin user:

```bash
make seed
```

### 4. Run the API Server

```bash
make run-api
```

Verify the server is running:
```bash
curl http://localhost:8080/api/v1/health
```

---

## Environment Variables

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `APP_NAME` | No | `sabree` | Application name |
| `APP_ENV` | No | `development` | `development` (text logs) or `production` (JSON logs, secure cookies) |
| `APP_PORT` | No | `8080` | HTTP server port |
| `GIN_MODE` | No | `debug` | `debug`, `release`, or `test` |
| `POSTGRES_DSN` | **Yes** | — | PostgreSQL connection string |
| `JWT_SECRET` | No | — | Secret key for signing tokens |
| `JWT_ACCESS_TTL` | No | `15m` | Access token lifetime |
| `JWT_REFRESH_TTL` | No | `168h` | Session lifetime |
| `RESEND_API_KEY` | No | — | Resend API key (logs emails locally if unset) |
| `MAIL_FROM` | No | `SABRE <noreply@example.com>` | Sender address (`Name <email@domain>`) |
| `FRONTEND_URL` | No | `http://localhost:3000` | Frontend base URL used in invite links |
| `CORS_ALLOWED_ORIGINS` | No | `http://localhost:3000` | Comma-separated allowed CORS origins |
| `SEED_ADMIN_EMAIL` | No | `admin@sabre.local` | Seeded admin email |
| `SEED_ADMIN_PASSWORD` | No | `Admin@12345` | Seeded admin password |
| `SEED_ADMIN_NAME` | No | `SABRE Admin` | Seeded admin full name |

---

## Makefile Commands

| Command | Description |
| --- | --- |
| `make run-api` | Start the HTTP API server |
| `make run-worker` | Start the background job worker |
| `make build` | Build `bin/api` and `bin/worker` binaries |
| `make test` | Run tests with race detector (`go test -v -race ./...`) |
| `make seed` | Seed initial SABRE internal org & admin user |
| `make migrate-up` | Apply all pending PostgreSQL migrations |
| `make migrate-down` | Roll back the latest migration |
| `make migrate-status` | Show migration status |
| `make migrate-create name=<name>` | Create a new SQL migration file |
| `make migrate-baseline` | Mark baseline migration `00001` as applied |
| `make swagger` | Regenerate OpenAPI docs in `docs/` |
| `make tidy` | Run `go mod tidy` |

---

## API Reference (`/api/v1`)

All API endpoints are versioned under `/api/v1` (with `/api/v2` and deprecation header helpers built into `internal/server/router.go`).

Protected routes accept either:
- `Authorization: Bearer <token>` header, or
- `sabre_session` HttpOnly cookie.

### Response Envelope

```json
{
  "success": true,
  "message": "ok",
  "data": {},
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

### System

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `GET` | `/api/v1/health` | Public | Server & PostgreSQL health check |
| `GET` | `/api/v1/hello` | Public | Smoke test endpoint |

### Auth & Invitations

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/auth/login` | Public | Authenticate and create session (returns token + sets HttpOnly cookie) |
| `POST` | `/api/v1/auth/accept-invite` | Public | Set password from invite token and activate pending project memberships |
| `GET` | `/api/v1/auth/me` | Authenticated | Return current authenticated user |
| `POST` | `/api/v1/auth/logout` | Authenticated | Revoke active session and clear cookie |
| `POST` | `/api/v1/auth/invite` | Authenticated | Invite a user and send a 48h activation email via Resend |

### Organizations

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/organizations` | SABRE staff | Create an organization |
| `GET` | `/api/v1/organizations` | Authenticated | Paginated list (all for staff, member orgs for clients) |
| `GET` | `/api/v1/organizations/:id` | Staff / Org member | Get organization details |
| `PATCH` | `/api/v1/organizations/:id` | Staff / Org owner | Update organization details |
| `DELETE` | `/api/v1/organizations/:id` | SABRE staff | Delete an organization |
| `GET` | `/api/v1/organizations/:id/members` | Staff / Org member | List organization members |

### Projects

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/projects` | SABRE staff | Create a project under an organization |
| `GET` | `/api/v1/projects` | Authenticated | Paginated list (`?organization_id=&include_archived=`) |
| `GET` | `/api/v1/projects/:projectId` | Staff / Active member | Get project details |
| `PATCH` | `/api/v1/projects/:projectId` | Staff / `client_admin` / `senior_planner` | Update project settings or archive/unarchive |
| `DELETE` | `/api/v1/projects/:projectId` | SABRE staff | Delete a project |
| `GET` | `/api/v1/projects/:projectId/members` | Staff / Active member | List project members (`?status=`) |
| `PATCH` | `/api/v1/projects/:projectId/members/:userId` | Staff / `client_admin` / `senior_planner` | Update member role or status |
| `GET` | `/api/v1/projects/:projectId/notification-prefs` | Staff / Active member | Get current user's notification preferences |
| `PATCH` | `/api/v1/projects/:projectId/notification-prefs` | Staff / Active member | Upsert current user's notification preferences |

### Programme Revisions, Gantt & Movement

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/projects/:projectId/revisions` | Staff / `senior_planner` / `client_admin` | Create a draft programme revision |
| `GET` | `/api/v1/projects/:projectId/revisions` | Staff / Active member | Paginated revisions (`?status=`) |
| `GET` | `/api/v1/projects/:projectId/current-revision` | Staff / Active member | Get current issued revision |
| `GET` | `/api/v1/projects/:projectId/revisions/:revisionId` | Staff / Active member | Get single revision details |
| `POST` | `/api/v1/projects/:projectId/revisions/:revisionId/issue` | Staff / `senior_planner` / `client_admin` | Issue revision, supersede previous, update project pointer & compute deltas |
| `POST` | `/api/v1/projects/:projectId/revisions/:revisionId/wbs` | Staff / `senior_planner` / `client_admin` | Bulk upsert WBS groups |
| `POST` | `/api/v1/projects/:projectId/revisions/:revisionId/activities` | Staff / `senior_planner` / `client_admin` | Bulk upsert activities & sync revision counts |
| `POST` | `/api/v1/projects/:projectId/revisions/:revisionId/relationships` | Staff / `senior_planner` / `client_admin` | Bulk upsert CPM activity relationships |
| `GET` | `/api/v1/projects/:projectId/revisions/:revisionId/gantt` | Staff / Active member | Gantt feed (`?search=&status=&critical=&max_float=`) |
| `GET` | `/api/v1/projects/:projectId/revisions/:revisionId/driving-path` | Staff / Active member | Ordered driving path activities |
| `GET` | `/api/v1/projects/:projectId/movement` | Staff / Active member | Activity deltas between revisions (`?from=&to=&only_moved=`) |
| `GET` | `/api/v1/projects/:projectId/activities/:activityCode/history` | Staff / Active member | Cross-revision history of an activity code |

---

## Adding a New Feature Module

1. Create a folder under `internal/modules/<feature>/` with:
   - `model.go` — domain structs
   - `dto.go` — request/response payloads with `binding` tags
   - `repository.go` — PostgreSQL queries (`pgxpool.Pool`)
   - `service.go` — business logic returning `apperror` errors
   - `handler.go` — Gin handlers using `internal/shared/response`
   - `routes.go` — `RegisterRoutes` method (use `middleware.RequireProjectAccess` for project-scoped routes)
2. Reuse shared utilities from `pkg/utils/` (`Slugify`, `IsValidUUID`, `GetEnv`, `IsUniqueViolation`, `Parse*Ptr`).
3. Wire the repository, service, handler, and route registrar inside `internal/app/app.go` under `router.V1(...)`.
