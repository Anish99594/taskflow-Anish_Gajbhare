# TaskFlow

<div align="center">
  <img src="docs/dashboard.png" alt="TaskFlow dashboard — project board with tasks grouped by status (To do, In progress, Done)" width="920" />
  <p><em>Project detail view in the web app (Docker Compose stack).</em></p>
</div>

## 1. Overview

TaskFlow is a small full-stack task manager: users register and sign in, create projects, add tasks with status/priority/assignee/due dates, and collaborate by assigning work. The stack is **Go 1.22** (Chi router, pgx, golang-migrate, JWT + bcrypt), **PostgreSQL 16**, **React 19 + TypeScript + Vite**, and **MUI v9** for UI. Docker Compose brings up database, API, and a static frontend served by nginx.

## 2. Architecture Decisions

- **Monorepo** with `backend/` and `frontend/` so one clone and one Compose file match the brief.
- **SQL migrations** (golang-migrate, versioned up/down files) are applied automatically when the API process starts—no separate manual step in Docker.
- **Access model**: a user sees projects they **own** or where they are **assigned** to at least one task. Project detail and task list use the same rule; mutating a project is **owner-only**. Task updates are allowed for **owner, assignee, or creator**; task delete is **owner or creator** (assignment spec).
- **`creator_id` on tasks** (extra column) is required to enforce “owner or creator can delete” without ambiguity.
- **`GET /users`** (authenticated) lists users for assignee pickers; it is not in the original bullet list but is necessary for assigning tasks to others in the UI.
- **Errors**: 400 validation payloads use `{ "error": "validation failed", "fields": { ... } }`; 401 vs 403 are kept distinct; 404 uses `{ "error": "not found" }`.
- **CORS** is configurable via `CORS_ORIGIN` (default `http://localhost:3000`).
- **Tradeoffs**: no refresh tokens; no role system beyond owner/assignee/creator; user list is capped (200) without pagination; passwords use bcrypt cost 12 as required.

**Intentionally omitted**: refresh tokens, org/team model, audit log, email verification, and production hardening (rate limits, WAF, etc.).

## 3. Running Locally

Prerequisites: Docker + Docker Compose only.

```bash
git clone https://github.com/Anish99594/taskflow-Anish_Gajbhare.git
cd taskflow-Anish_Gajbhare
cp .env.example .env
# Edit .env if port 3000 is busy: set WEB_PORT=3001 and CORS_ORIGIN=http://localhost:3001
docker compose up --build
```

The API service gets `DATABASE_URL` from `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` with host `db`, so a shell `DATABASE_URL=...@localhost...` cannot break migrations inside Docker.

- **Web UI**: http://localhost:3000 (or the host port you set in `WEB_PORT`)
- **API**: http://localhost:8080

If `WEB_PORT` is already taken, set e.g. `WEB_PORT=3001` in `.env` before `docker compose up`.

## 4. Running Migrations

Migrations run **automatically** when the API container starts (`migrate.Up` in `cmd/api/main.go`). To run them manually against a database (e.g. local Postgres):

```bash
cd backend
migrate -path migrations -database "$DATABASE_URL" up
migrate -path migrations -database "$DATABASE_URL" down 1   # example: one step down
```

(Install [golang-migrate CLI](https://github.com/golang-migrate/migrate) if you do not have it.)

## 5. Test Credentials

Seed data is applied by migration `000002_seed` (idempotent inserts).

| Field    | Value           |
|----------|-----------------|
| Email    | `test@example.com` |
| Password | `password123`      |

## 6. API Reference

Base URL: `http://localhost:8080`  
All JSON responses use `Content-Type: application/json`. Authenticated routes need `Authorization: Bearer <access_token>`.

### Auth

**POST /auth/register** — body `{ "name", "email", "password" }`  
→ `201` `{ "access_token", "expires_in", "user" }`

**POST /auth/login** — body `{ "email", "password" }`  
→ `200` same shape as register.

### Users (UI helper)

**GET /users** — list users (`id`, `name`, `email`, `created_at`) for assignee selection.  
→ `200` `{ "users": [ ... ] }`

### Projects

**GET /projects** — projects the user owns or has assignments in. Optional pagination: `?page=&limit=` (returns `X-Total-Count`).  
**POST /projects** — `{ "name", "description?" }`  
**GET /projects/:id** — project plus all tasks.  
**PATCH /projects/:id** — owner only; `{ "name?", "description?" }` (`description: null` clears).  
**DELETE /projects/:id** — owner only; deletes tasks.  
**GET /projects/:id/stats** — `{ "by_status": [...], "by_assignee": [...] }` (bonus).  
**GET /projects/:id/tasks** — query `?status=todo|in_progress|done&assignee=<uuid>`; optional `page`/`limit`.  
**POST /projects/:id/tasks** — create task.

### Tasks

**PATCH /tasks/:id** — partial update; JSON keys: `title`, `description` (null clears), `status`, `priority`, `assignee_id` (null unassigns), `due_date` (null clears).  
**DELETE /tasks/:id** — project owner or task creator.

### Example: login

```bash
curl -s -X POST http://localhost:8080/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"test@example.com","password":"password123"}'
```

## 7. What You’d Do With More Time

- Refresh tokens, shorter access TTL, and key rotation.
- Proper membership model (invite users to projects) instead of inferring access from assignments only.
- E2E tests (Playwright) and richer backend integration tests with testcontainers.
- OpenAPI spec + generated clients; stricter pagination defaults.
- Drag-and-drop columns (bonus) and optimistic patches beyond status.
- Split seed data out of migrations if the product needed repeatable “empty” environments.

## Bonus (implemented)

- Pagination on `GET /projects` and `GET /projects/:id/tasks` with `X-Total-Count`.
- `GET /projects/:id/stats`.
- Integration-style HTTP tests (`go test -tags=integration ./test/integration/...` against a running API; see file header).
- JWT unit round-trip test; JSON helper test.
- Dark mode toggle persisted in `localStorage`.
- Optimistic task status updates with revert on error.

### Integration tests

With the stack up:

```bash
cd backend
go test -tags=integration ./test/integration/...
```

Optional: `TASKFLOW_API_URL=http://localhost:8080` (default).

### Local dev without Docker (optional)

```bash
# Terminal 1: Postgres with matching DATABASE_URL
cd backend && go run ./cmd/api

# Terminal 2
cd frontend && npm install && npm run dev -- --port 3000
```

Set `VITE_API_URL=http://localhost:8080` in `frontend/.env.development.local` if needed.

## License

Submitted as a hiring exercise; not licensed for reuse.
