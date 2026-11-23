package repositories

import (
	"context"
	"time"

	"9itchi-schedule-api/models/db"

	"github.com/jackc/pgx/v5"
)

const taskColumns = `id, type, payload, run_at, status, attempts, last_error, created_at, updated_at`

// ScheduleRepository is the only layer that touches PostgreSQL for schedule data.
type ScheduleRepository interface {
	Create(ctx context.Context, task *db.ScheduledTask) (*db.ScheduledTask, error)
	Cancel(ctx context.Context, id string) error
	List(ctx context.Context, status string, limit, offset int) ([]db.ScheduledTask, error)
	Count(ctx context.Context, status string) (int, error)
	ClaimDue(ctx context.Context, limit int) ([]db.ScheduledTask, error)
	MarkDone(ctx context.Context, id string) error
	Retry(ctx context.Context, id string, runAt time.Time, lastError string) error
	MarkFailed(ctx context.Context, id, lastError string) error
	Release(ctx context.Context, id string) error
}

type scheduleRepository struct {
	store *Store
}

func NewScheduleRepository(store *Store) ScheduleRepository {
	return &scheduleRepository{store: store}
}

func (r *scheduleRepository) Create(ctx context.Context, task *db.ScheduledTask) (*db.ScheduledTask, error) {
	ctx, cancel := QueryTimeout(ctx)
	defer cancel()
	rows, err := r.store.Conn(ctx).Query(ctx, `
		INSERT INTO scheduled_tasks (type, payload, run_at)
		VALUES ($1, $2, $3)
		RETURNING `+taskColumns, task.Type, task.Payload, task.RunAt)
	if err != nil {
		return nil, MapError(err)
	}
	created, err := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[db.ScheduledTask])
	return created, MapError(err)
}

func (r *scheduleRepository) Cancel(ctx context.Context, id string) error {
	ctx, cancel := QueryTimeout(ctx)
	defer cancel()
	tag, err := r.store.Conn(ctx).Exec(ctx,
		`DELETE FROM scheduled_tasks WHERE id = $1 AND status = 'pending'`, id)
	if err != nil {
		return MapError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *scheduleRepository) List(ctx context.Context, status string, limit, offset int) ([]db.ScheduledTask, error) {
	ctx, cancel := QueryTimeout(ctx)
	defer cancel()
	var rows pgx.Rows
	var err error
	if status == "" {
		rows, err = r.store.Conn(ctx).Query(ctx, `
			SELECT `+taskColumns+` FROM scheduled_tasks
			ORDER BY created_at DESC, id DESC
			LIMIT $1 OFFSET $2`, limit, offset)
	} else {
		rows, err = r.store.Conn(ctx).Query(ctx, `
			SELECT `+taskColumns+` FROM scheduled_tasks
			WHERE status = $1
			ORDER BY created_at DESC, id DESC
			LIMIT $2 OFFSET $3`, status, limit, offset)
	}
	if err != nil {
		return nil, MapError(err)
	}
	tasks, err := pgx.CollectRows(rows, pgx.RowToStructByName[db.ScheduledTask])
	return tasks, MapError(err)
}

func (r *scheduleRepository) Count(ctx context.Context, status string) (int, error) {
	ctx, cancel := QueryTimeout(ctx)
	defer cancel()
	var count int
	var err error
	if status == "" {
		err = r.store.Conn(ctx).QueryRow(ctx, `SELECT count(*) FROM scheduled_tasks`).Scan(&count)
	} else {
		err = r.store.Conn(ctx).QueryRow(ctx,
			`SELECT count(*) FROM scheduled_tasks WHERE status = $1`, status).Scan(&count)
	}
	return count, MapError(err)
}

func (r *scheduleRepository) ClaimDue(ctx context.Context, limit int) ([]db.ScheduledTask, error) {
	ctx, cancel := QueryTimeout(ctx)
	defer cancel()
	rows, err := r.store.Conn(ctx).Query(ctx, `
		WITH due AS (
			SELECT id FROM scheduled_tasks
			WHERE status = 'pending' AND run_at <= now()
			ORDER BY run_at, id
			FOR UPDATE SKIP LOCKED
			LIMIT $1
		)
		UPDATE scheduled_tasks AS task
		SET status = 'running', attempts = task.attempts + 1, updated_at = now()
		FROM due
		WHERE task.id = due.id
		RETURNING task.id AS id, task.type AS type, task.payload AS payload,
		          task.run_at AS run_at, task.status AS status, task.attempts AS attempts,
		          task.last_error AS last_error, task.created_at AS created_at,
		          task.updated_at AS updated_at`, limit)
	if err != nil {
		return nil, MapError(err)
	}
	tasks, err := pgx.CollectRows(rows, pgx.RowToStructByName[db.ScheduledTask])
	return tasks, MapError(err)
}

func (r *scheduleRepository) MarkDone(ctx context.Context, id string) error {
	return r.setResult(ctx, `UPDATE scheduled_tasks SET status = 'done', last_error = NULL, updated_at = now() WHERE id = $1 AND status = 'running'`, id)
}

func (r *scheduleRepository) Retry(ctx context.Context, id string, runAt time.Time, lastError string) error {
	return r.setResult(ctx, `UPDATE scheduled_tasks SET status = 'pending', run_at = $2, last_error = $3, updated_at = now() WHERE id = $1 AND status = 'running'`, id, runAt, lastError)
}

func (r *scheduleRepository) MarkFailed(ctx context.Context, id, lastError string) error {
	return r.setResult(ctx, `UPDATE scheduled_tasks SET status = 'failed', last_error = $2, updated_at = now() WHERE id = $1 AND status = 'running'`, id, lastError)
}

func (r *scheduleRepository) Release(ctx context.Context, id string) error {
	return r.setResult(ctx, `UPDATE scheduled_tasks SET status = 'pending', attempts = GREATEST(attempts - 1, 0), updated_at = now() WHERE id = $1 AND status = 'running'`, id)
}

func (r *scheduleRepository) setResult(ctx context.Context, query string, args ...any) error {
	ctx, cancel := QueryTimeout(ctx)
	defer cancel()
	tag, err := r.store.Conn(ctx).Exec(ctx, query, args...)
	if err != nil {
		return MapError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
