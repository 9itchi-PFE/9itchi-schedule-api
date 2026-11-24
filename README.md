# 9itchi-schedule-api

Background scheduling: due scheduled emails, scraping/aggregation runs, expired job cleanup. Stateless, scalable workers.

Port `8091`, health `/health`. Pending tasks are claimed using PostgreSQL `SKIP LOCKED`; failed tasks retry up to three attempts with exponential backoff. `SCHEDULER_INTERVAL` controls polling (default `30s`).
Tasks left in `running` by an abrupt process exit are not automatically reclaimed.

## Endpoints

| Method | Path | Access | Handler |
|---|---|---|---|
| POST | `/internal/schedules` | internal | CreateTask |
| DELETE | `/internal/schedules/:id` | internal | CancelTask |
| GET | `/admin/schedules?page=&page_size=&status=` | admin | ListTasks |
| POST | `/admin/scrapers/:source/run` | admin | Queue a scrape task (starts the due collections in job-api) |

Task types are `email_dispatch` (payload requires `email_id`), `job_cleanup`, and `scrape` (payload requires `source`). Create requests include an RFC3339 `run_at`. A scrape task asks job-api to start the due collections.

## Run

```
cp .env.example .env
go run main.go
```

## Offer collection and cleanup (sprint 3)

Every `COLLECT_INTERVAL` (default `1h`, first run at start), the service calls job-api `POST /internal/sources/run-due`: job-api starts the careers pages whose last run is older than their own frequency, one after another, in the background. Once a day it also calls `DELETE /internal/jobs/expired`. Failures are logged and retried at the next tick. Several instances may run this: job-api claims each source once and the cleanup is harmless twice.
