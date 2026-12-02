# SABRE Backend

Production Go backend API & AI platform for **SABRE Construction Planning Intelligence**, built with a modular monolith architecture on **Gin** and **PostgreSQL**.

## Tech Stack

- **Language & HTTP Framework:** Go, [Gin](https://github.com/gin-gonic/gin)
- **Database:** PostgreSQL 16+ (Neon / RDS / self-hosted) via [`pgx/v5`](https://github.com/jackc/pgx) + [`pgvector`](https://github.com/pgvector/pgvector-go)
- **Migrations:** [`goose/v3`](https://github.com/pressly/goose) (embedded CLI under `cmd/migrate`, Neon PgBouncer compatible)
- **Background Jobs:** [`river`](https://github.com/riverqueue/river) (PostgreSQL-backed queue under `cmd/worker`)
- **Programme Parsers & CPM Engine:** Pure Go CPM Engine (`internal/domain/cpm`), native MS Project `.xml` parser, plus Python/MPXJ sidecar (`services/mpxj-parser`) for Asta Powerproject `.pp`, MS Project `.mpp`, and Primavera `.xer`
- **AI Models & Governance:** Multi-tier OpenAI-compatible client (**Sol** for planning/analysis, **Luna** for classification, **Astra** for admin-locked Deep Analysis, plus audio transcription) with per-project monthly usage tracking & limits
- **Storage, Email & Reporting:** S3/Cloudflare R2 SigV4 presigned uploads & per-project isolation, Inbound Email webhook with full audit trail, [Resend](https://github.com/resend/resend-go), [Excelize](https://github.com/qax-os/excelize)
- **Security & Observability:** Invite-only onboarding, Argon2id password hashing, SHA-256 session tokens (HttpOnly cookie + Bearer), project-level RBAC middleware, immutable `audit_logs`, `log/slog` with `X-Request-ID`

---

## Project Structure

```text
sabree_backend/
├── cmd/
│   ├── api/                        # HTTP API server entry point
│   ├── worker/                     # River background worker (email, voice transcription & scheduled cut-offs)
│   ├── migrate/                    # Goose migration CLI
│   └── seed/                       # Initial SABRE internal org & staff admin seeder
│
├── internal/
│   ├── app/                        # Dependency wiring, route mounting & graceful shutdown
│   ├── config/                     # Typed environment configuration
│   ├── domain/
│   │   └── cpm/                    # Pure Go CPM engine (forward/backward pass, float, critical path)
│   ├── server/                     # Versioned Gin router (/api/v1, /api/v2) & HTTP server
│   ├── middleware/                 # Auth, Project RBAC, CORS, structured logger, X-Request-ID
│   ├── modules/
│   │   ├── auth/                   # Login, logout, me, invite, accept-invite & forgot/reset password
│   │   ├── user/                   # User profile, password change & staff directory
│   │   ├── organization/           # Organizations & organization members
│   │   ├── projects/               # Projects, dashboard, members, notification prefs & AI usage summary
│   │   ├── programme/              # Revisions, import (.xml/.pp/.mpp/.xer), WBS, activities, Gantt, driving path & movement
│   │   ├── events/                 # Project events, chronology & activity links
│   │   ├── risks/                  # Risks & opportunities, activity impacts & history
│   │   ├── evidence/               # Presigned R2/S3 uploads, site evidence (FTS) & evidence traces
│   │   ├── inbound/                # Project inbound email webhook, attachment storage & auto voice transcription
│   │   ├── review/                 # AI planner review queue (approve/amend/reject/defer/clarify) + audit trail
│   │   ├── scenarios/              # What-if CPM scenarios & live non-destructive simulation
│   │   ├── reports/                # Formal reports, lookahead rows & Excel (.xlsx) export
│   │   ├── analysis/               # SABRE Analysis Q&A threads & out-of-cycle planner requests
│   │   ├── sabreai/                # Sol/Luna/Astra AI endpoints, live CPM Q&A, usage guard & cut-off review pack
│   │   ├── notifications/          # In-app notifications & project audit logs
│   │   ├── leads/                  # Public /book-a-call consultation leads
│   │   ├── health/                 # Health & DB readiness check
│   │   └── hello/                  # Smoke test endpoint
│   ├── infrastructure/             # postgres, storage (S3/R2), mailer, ai, parser, queue, excel
│   ├── jobs/                       # River workers (send_email, transcribe_audio, scheduled_cutoff)
│   └── shared/                     # apperror, logger, pagination, response, validator
│
├── services/
│   └── mpxj-parser/                # FastAPI + MPXJ sidecar container for Asta (.pp) & MS Project (.mpp)
├── pkg/
│   ├── security/                   # Argon2id password hashing & cryptographic tokens
│   └── utils/                      # Centralized helpers (env, parse, pgerr, string, uuid)
├── migrations/postgres/            # Goose SQL migrations (00001_init.sql, 00002_phase3.sql)
├── deployments/docker/             # Multi-stage Dockerfile & docker-compose.yml (postgres + mpxj + api)
├── scripts/                        # check.sh & backup_and_verify.sh (nightly dump + restore test)
├── .github/workflows/              # ci.yml & nightly-backup.yml
├── tests/integration/              # Integration tests
└── Makefile                        # Common development commands
```

---

## Getting Started

### Prerequisites

- Go 1.24+
- PostgreSQL 16+ (local or [Neon](https://neon.tech))
- Docker (optional, for running the MPXJ `.pp`/`.mpp` sidecar and local compose stack)

### 1. Configure Environment

```bash
cp .env.example .env
```

Generate a 256-bit secret for `JWT_SECRET`:
```bash
openssl rand -hex 32
```

### 2. Run Migrations & Seed Admin

```bash
make migrate-up
make seed
```
*(If your initial `00001` schema was already created manually on Neon, run `make migrate-baseline` first, then `make migrate-up` for `00002_phase3.sql`.)*

### 3. Start the API & Worker

```bash
make run-api
make run-worker
```

To run the optional MPXJ sidecar for Asta `.pp` and MS Project `.mpp` imports:
```bash
docker compose -f deployments/docker/docker-compose.yml up --build mpxj
```

---

## Makefile Commands

| Command | Description |
| --- | --- |
| `make run-api` | Start the HTTP API server |
| `make run-worker` | Start the River background job worker |
| `make build` | Build `bin/api` and `bin/worker` binaries |
| `make test` | Run unit & integration tests (`go test -v -race ./...`) |
| `make check` | Run full vet, race tests, and build (`scripts/check.sh`) |
| `make backup` | Run compressed DB backup, optional restore test & S3/R2 upload |
| `make seed` | Seed initial SABRE internal org & admin user |
| `make migrate-up` | Apply all pending PostgreSQL migrations |
| `make migrate-down` | Roll back the latest migration |
| `make migrate-status` | Show migration status |
| `make migrate-create name=<name>` | Create a new SQL migration file |
| `make migrate-baseline` | Mark baseline migration `00001` as applied |
| `make swagger` | Regenerate OpenAPI docs in `docs/` |
| `make tidy` | Run `go mod tidy` |

---

## Environment Variables

See [.env.example](.env.example) for the complete template:

| Group | Variables |
| --- | --- |
| **App & CORS** | `APP_NAME`, `APP_ENV`, `APP_PORT`, `GIN_MODE`, `CORS_ALLOWED_ORIGINS` |
| **Database** | `POSTGRES_DSN` *(required; use `sslmode=require` on Neon)* |
| **Auth & Seed** | `JWT_SECRET`, `JWT_ACCESS_TTL`, `JWT_REFRESH_TTL`, `SEED_ADMIN_EMAIL`, `SEED_ADMIN_PASSWORD`, `SEED_ADMIN_NAME` |
| **Email & Inbound** | `RESEND_API_KEY`, `MAIL_FROM`, `FRONTEND_URL`, `INBOUND_WEBHOOK_SECRET` |
| **Object Storage (R2 / S3)** | `STORAGE_ENDPOINT`, `STORAGE_REGION`, `STORAGE_BUCKET`, `STORAGE_ACCESS_KEY_ID`, `STORAGE_SECRET_ACCESS_KEY` |
| **AI Models** | `AI_BASE_URL`, `AI_API_KEY`, `AI_MODEL_SOL`, `AI_MODEL_LUNA`, `AI_MODEL_ASTRA`, `AI_MODEL_TRANSCRIBE` |
| **Programme Parser** | `MPXJ_PARSER_URL` *(for `.pp`, `.mpp`, `.xer`; `.xml` parses natively in Go)* |

---

## API Reference (`/api/v1`)

Protected routes accept either `Authorization: Bearer <token>` or the `sabre_session` HttpOnly cookie.

### Public & System

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `GET` | `/api/v1/health` | Public | Server & PostgreSQL health check |
| `GET` | `/api/v1/hello` | Public | Smoke test |
| `POST` | `/api/v1/leads` | Public | Website `/book-a-call` consultation lead submission |
| `POST` | `/api/v1/webhooks/inbound-email` | Webhook secret | Project inbound email, attachment upload & auto voice-note transcription enqueue |

### Auth, Users & Organizations

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/auth/login` | Public | Authenticate and create session |
| `POST` | `/api/v1/auth/accept-invite` | Public | Set password from invite token & activate memberships |
| `POST` | `/api/v1/auth/forgot-password` | Public | Send 1-hour password reset email via Resend |
| `POST` | `/api/v1/auth/reset-password` | Public | Reset password & revoke active sessions |
| `GET` | `/api/v1/auth/me` | Auth | Current session user |
| `POST` | `/api/v1/auth/logout` | Auth | Revoke session |
| `POST` | `/api/v1/auth/invite` | Auth | Invite user via Resend email (48h token) |
| `GET` / `PATCH` | `/api/v1/users/me` | Auth | Get / update current user profile |
| `PATCH` | `/api/v1/users/me/password` | Auth | Change password |
| `GET` | `/api/v1/users` | SABRE staff | Paginated user directory |
| `POST` / `GET` | `/api/v1/organizations` | Staff / Auth | Create / list organizations |
| `GET` / `PATCH` / `DELETE` | `/api/v1/organizations/:id` | Staff / Owner | Organization details, update, delete |
| `GET` | `/api/v1/organizations/:id/members` | Staff / Member | List organization members |
| `GET` / `PATCH` | `/api/v1/leads` / `/:id` | SABRE staff | Manage consultation leads |

### Projects, Notifications & Audit Logs

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `POST` / `GET` | `/api/v1/projects` | Staff / Auth | Create / list projects |
| `GET` / `PATCH` / `DELETE` | `/api/v1/projects/:projectId` | RBAC | Project details, settings, admin-locked AI limits |
| `GET` / `PATCH` | `/api/v1/projects/:projectId/members` / `/:userId` | RBAC | Manage project members & access roles |
| `GET` / `PATCH` | `/api/v1/projects/:projectId/notification-prefs` | Member | Per-project notification preferences |
| `GET` | `/api/v1/projects/:projectId/ai-usage` | Member | Monthly Sabre Analysis & Deep Analysis usage vs limits |
| `GET` | `/api/v1/projects/:projectId/dashboard` | Member | Aggregated dashboard KPIs, driving path, counts & AI usage |
| `GET` | `/api/v1/projects/:projectId/audit-logs` | Planner / Admin | Immutable project audit trail |
| `GET` / `POST` / `PATCH` | `/api/v1/notifications` (`unread-count`, `read-all`, `/:id/read`) | Auth | In-app notifications |

### Programme, CPM Scenarios & Import

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/projects/:projectId/programme/import` | Planner / Admin | Import `.xml`, `.pp`, `.mpp`, or `.xer` into a new revision |
| `POST` / `GET` | `/api/v1/projects/:projectId/revisions` | Planner / Member | Create / list revisions |
| `GET` | `/api/v1/projects/:projectId/current-revision` | Member | Current issued revision |
| `GET` | `/api/v1/projects/:projectId/revisions/:revisionId` | Member | Revision details |
| `POST` | `/api/v1/projects/:projectId/revisions/:revisionId/issue` | Planner / Admin | Issue revision, supersede previous & compute deltas |
| `POST` | `/api/v1/projects/:projectId/revisions/:revisionId/{wbs,activities,relationships}` | Planner / Admin | Bulk upsert WBS, activities, CPM links |
| `GET` | `/api/v1/projects/:projectId/revisions/:revisionId/gantt` | Member | Filtered Gantt payload |
| `GET` | `/api/v1/projects/:projectId/revisions/:revisionId/driving-path` | Member | Ordered driving path |
| `GET` | `/api/v1/projects/:projectId/movement` | Member | Revision-to-revision activity movement deltas |
| `GET` | `/api/v1/projects/:projectId/activities/:activityCode/history` | Member | Cross-revision activity history |
| `POST` | `/api/v1/projects/:projectId/scenarios/simulate` | Writer | Live non-destructive CPM what-if simulation (optional save) |
| `POST` / `GET` / `PATCH` / `DELETE` | `/api/v1/projects/:projectId/scenarios` / `/:scenarioId` | RBAC | Saved what-if scenarios |

### Uploads, Evidence, Events, Risks, Review, Reports & Sabre AI

| Method | Path | Access | Description |
| --- | --- | --- | --- |
| `POST` | `/api/v1/projects/:projectId/uploads/presign` | Uploader | Presigned S3/R2 upload URL (isolated per project) |
| `GET` | `/api/v1/projects/:projectId/uploads/:uploadId/download-url` | Member | Signed download URL |
| `POST` / `GET` / `PATCH` / `DELETE` | `/api/v1/projects/:projectId/uploads` | RBAC | Upload registry & processing status |
| `POST` / `GET` / `DELETE` | `/api/v1/projects/:projectId/evidence` / `evidence-traces` | RBAC | Site evidence (PostgreSQL FTS) & quote traceability |
| `POST` / `GET` / `PATCH` / `DELETE` | `/api/v1/projects/:projectId/events` (`/:eventId/chronology`, `/activities`) | RBAC | Events register & chronology |
| `POST` / `GET` / `PATCH` / `DELETE` | `/api/v1/projects/:projectId/risks` (`/:riskId/impacts`, `/history`) | RBAC | Risks & opportunities register |
| `GET` / `POST` / `PATCH` / `DELETE` | `/api/v1/projects/:projectId/review-proposals` (`review-queue/summary`, `/:proposalId/decision`) | RBAC | Planner review queue (approve/amend/reject/defer/clarify) + audit log |
| `POST` / `GET` / `PATCH` / `DELETE` | `/api/v1/projects/:projectId/reports` (`/:reportId`, `/:reportId/export.xlsx`) | RBAC | Formal reports, lookahead rows & Excel `.xlsx` download |
| `POST` / `GET` / `DELETE` | `/api/v1/projects/:projectId/analysis/threads` (`/:threadId/messages`) | RBAC | Analysis Q&A history |
| `POST` / `GET` / `PATCH` / `DELETE` | `/api/v1/projects/:projectId/planner-requests` / `/:requestId` | RBAC | Out-of-cycle planner requests |
| `POST` | `/api/v1/projects/:projectId/ai/classify` | Writer | Luna document classification |
| `POST` | `/api/v1/projects/:projectId/ai/ask` | Writer | Sol Sabre Analysis / admin-locked Astra Deep Analysis with live CPM engine context |
| `POST` | `/api/v1/projects/:projectId/ai/run-cutoff` | Planner / Admin | Sol facts-only cut-off review pack (proposals, events, risks/opportunities, traces & clarifications) |
| `POST` | `/api/v1/projects/:projectId/ai/transcribe` | Writer | Voice note audio transcription |

---

## Nightly Backups & Automated Restore Testing

Configure the following GitHub repository secrets to enable [.github/workflows/nightly-backup.yml](.github/workflows/nightly-backup.yml):

- `POSTGRES_DSN`
- `BACKUP_STORAGE_ENDPOINT`
- `BACKUP_STORAGE_REGION`
- `BACKUP_STORAGE_BUCKET`
- `BACKUP_STORAGE_ACCESS_KEY_ID`
- `BACKUP_STORAGE_SECRET_ACCESS_KEY`

Every night at `02:00 UTC`, the workflow dumps PostgreSQL in compressed custom format, verifies integrity by restoring into a fresh `pgvector/pgvector:pg16` container, checks core tables, and uploads the dump + SHA-256 checksum to the backup bucket.
