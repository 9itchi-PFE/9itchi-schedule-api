package mocks

import (
	"context"
	"time"

	"9itchi-schedule-api/models/db"
)

type ScheduleRepository struct {
	CreateFunc     func(context.Context, *db.ScheduledTask) (*db.ScheduledTask, error)
	CancelFunc     func(context.Context, string) error
	ListFunc       func(context.Context, string, int, int) ([]db.ScheduledTask, error)
	CountFunc      func(context.Context, string) (int, error)
	ClaimDueFunc   func(context.Context, int) ([]db.ScheduledTask, error)
	MarkDoneFunc   func(context.Context, string) error
	RetryFunc      func(context.Context, string, time.Time, string) error
	MarkFailedFunc func(context.Context, string, string) error
	ReleaseFunc    func(context.Context, string) error
}

func (m *ScheduleRepository) Create(ctx context.Context, task *db.ScheduledTask) (*db.ScheduledTask, error) {
	return m.CreateFunc(ctx, task)
}

func (m *ScheduleRepository) Cancel(ctx context.Context, id string) error {
	return m.CancelFunc(ctx, id)
}

func (m *ScheduleRepository) List(ctx context.Context, status string, limit, offset int) ([]db.ScheduledTask, error) {
	return m.ListFunc(ctx, status, limit, offset)
}

func (m *ScheduleRepository) Count(ctx context.Context, status string) (int, error) {
	return m.CountFunc(ctx, status)
}

func (m *ScheduleRepository) ClaimDue(ctx context.Context, limit int) ([]db.ScheduledTask, error) {
	return m.ClaimDueFunc(ctx, limit)
}

func (m *ScheduleRepository) MarkDone(ctx context.Context, id string) error {
	return m.MarkDoneFunc(ctx, id)
}

func (m *ScheduleRepository) Retry(ctx context.Context, id string, runAt time.Time, lastError string) error {
	return m.RetryFunc(ctx, id, runAt, lastError)
}

func (m *ScheduleRepository) MarkFailed(ctx context.Context, id, lastError string) error {
	return m.MarkFailedFunc(ctx, id, lastError)
}

func (m *ScheduleRepository) Release(ctx context.Context, id string) error {
	return m.ReleaseFunc(ctx, id)
}
