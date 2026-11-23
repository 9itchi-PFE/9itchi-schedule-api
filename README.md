# 9itchi-schedule-api

Background scheduling: due scheduled emails, scraping/aggregation runs, expired job cleanup. Stateless, scalable workers.

Port `8091`, health `/health`. Skeleton only: every endpoint returns `501 not implemented` until built.

## Endpoints

| Method | Path | Access | Handler |
|---|---|---|---|
| POST | `/internal/schedules` | internal | CreateTask |
| DELETE | `/internal/schedules/:id` | internal | CancelTask |
| GET | `/admin/schedules` | admin | ListTasks |
| POST | `/admin/scrapers/:source/run` | admin | RunScraper |

## Run

```
cp .env.example .env
go run main.go
```
