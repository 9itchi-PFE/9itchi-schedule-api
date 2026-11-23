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
| POST | `/admin/scrapers/:source/run` | admin | Queue a scraper placeholder task |

Task types are `email_dispatch` (payload requires `email_id`), `job_cleanup`, and `scrape` (payload requires `source`). Create requests include an RFC3339 `run_at`. Scrape execution is currently a no-op.

## Run

```
cp .env.example .env
go run main.go
```
