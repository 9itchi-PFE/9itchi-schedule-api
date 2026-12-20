# 9itchi Schedule API
DB-backed task queue (scheduled emails) plus periodic runner: due job sources, expired job cleanup, alerts, renewal reminders, CV tips. Port 8091, DB `schedule`. No RabbitMQ.

## Conventions (shared by every 9itchi Go service)
- `handlers/` thin (validate, authorize, call service, JSON) -> `services/` all logic, returns `(T, *models.ApiError)` -> `repositories/` only Postgres, plain errors (`ErrNotFound`, `ErrConflict`). Error body `{"error": "..."}`.
- DB calls use `repositories.QueryTimeout`; multi-table writes `Store.WithTx`.
- Schema: add `migrations/NNNN_name.sql` (goose, embedded, runs at startup). Never edit a merged migration.
- Auth: `Authorization: Bearer` AES-GCM-wrapped HS256 JWT (claims `id`, `email`, `role`, `typ`, `exp`; access only). `/admin/*` = `RequireRole("admin")`. `/internal/*` = `x-api-key` (`INTERNAL_API_KEY`), blocked by nginx.
- Env only, validated in `utils/config.go`. Common: `PORT`, `ENVIRONMENT`, `DATABASE_URL`, `ITCHI_SECRET_KEY`, `ITCHI_ENCRYPTION_KEY`, `INTERNAL_API_KEY`, `INTERNAL_API_KEY_REQUIRED`. Never log tokens, passwords, PII.
- Tests: `{resource}_test.go`, testify, func-field fakes (no testify/mock), success + error paths. Repo tests: `//go:build integration`, embedded Postgres.
- Check: `gofmt -l .; go build ./... && go vet ./... && go test ./...`; `go test -tags integration -count=1 ./repositories/...`; `golangci-lint run`.

## Routes
- Admin: `GET /admin/schedules`; `POST /admin/scrapers/:source/run`.
- Internal: `POST /internal/schedules` (payload max 16 KiB), `DELETE /internal/schedules/:id`. No user routes.

## Data, peers
- Table `scheduled_tasks`: `type` (`email_dispatch` | `job_cleanup` | `scrape`), `status` (`pending` | `running` | `done` | `failed`), `payload jsonb`, `run_at`, `attempts`, `last_error`. One migration `0001_init.sql`.
- Peers (all `x-api-key`): email `POST /internal/emails/:id/dispatch`; job `POST /internal/sources/run-due`, `DELETE /internal/jobs/expired`, `POST /internal/alerts/closing|matches`, `POST /internal/logos/fill`, `POST /internal/books/auto-publish`; payments `POST /internal/subscriptions/renewal-reminders`, `POST /internal/payments/expire-pending`; resume `POST /internal/tips/send`; notification `POST /internal/nudges/activation`.
- Env: `EMAIL_API_URL`, `JOB_API_URL`, `PAYMENTS_API_URL`, `RESUME_API_URL`, `NOTIFICATION_API_URL`, `SCHEDULER_INTERVAL` (default 30s), `COLLECT_INTERVAL` (default 1h, min 1m).

## How it runs
- No cron lib: `time.Ticker` loops. `core/tasks.go` `Handlers` = `map[type]func(ctx, payload)`.
- `Runner`: `ClaimDue` batch 10 every `SCHEDULER_INTERVAL`, max 3 attempts, exponential retry from 30 s. `email_dispatch` needs `payload.email_id`.
- `Periodic`: job `RunDueSources` every `COLLECT_INTERVAL`, cleanup every 24 h. Logo fill (`POST /internal/logos/fill` `{"limit":20}`, job-api answers 202 `{"started":bool}` and works in the background) every hour, all day; books auto-publish (`POST /internal/books/auto-publish` `{}`, 202 `{"started":bool}`) likewise every hour, all day. Payment expiry (`POST /internal/payments/expire-pending`) runs every tick, day and night; reminders, alerts, tips and activation nudges only 08:00-20:00 Tunis (fixed UTC+1). Activation nudges (`POST /internal/nudges/activation`; notification-api decides who: no CV after 24 h, no application 3 days after the CV; once per student) are asked at most once an hour (`nudgesEvery`, stamped before the call so a failure waits the hour too), not at every `SCHEDULER_INTERVAL` tick; peer failures are logged. Peer failures logged, retried next tick.
- Multiple instances are safe: peers claim each source/alert/subscription once; cleanup idempotent.
- Shutdown order: cancel worker, drain server, close pool.

## Gotchas
- `POST /admin/scrapers/:source/run` ignores `:source` and runs all due sources.
