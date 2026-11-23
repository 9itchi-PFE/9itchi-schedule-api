package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"9itchi-schedule-api/core"
	"9itchi-schedule-api/models/db"
	"9itchi-schedule-api/repositories"
	"9itchi-schedule-api/utils"

	"go.uber.org/zap"
)

const (
	maxAttempts  = 3
	claimBatch   = 10
	retryBase    = 30 * time.Second
	failureLabel = "task execution failed"
)

type Runner struct {
	repo     repositories.ScheduleRepository
	handlers core.Handlers
}

func NewRunner(repo repositories.ScheduleRepository, handlers core.Handlers) *Runner {
	return &Runner{repo: repo, handlers: handlers}
}

func (r *Runner) Run(ctx context.Context, interval time.Duration) error {
	if interval <= 0 {
		return errors.New("scheduler interval must be positive")
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := r.RunOnce(ctx); err != nil && ctx.Err() == nil {
				utils.Logger.Error("scheduler run failed", zap.Error(err))
			}
		}
	}
}

func (r *Runner) RunOnce(ctx context.Context) error {
	tasks, err := r.repo.ClaimDue(ctx, claimBatch)
	if err != nil {
		return fmt.Errorf("claim due tasks: %w", err)
	}
	for i := range tasks {
		if ctx.Err() != nil {
			return r.releaseRemaining(tasks[i:])
		}
		task := tasks[i]
		handler, ok := r.handlers[task.Type]
		if !ok {
			if err := r.finishFailure(task); err != nil {
				return errors.Join(err, r.releaseRemaining(tasks[i:]))
			}
			continue
		}
		if err := handler(ctx, task.Payload); err != nil {
			if ctx.Err() != nil {
				return r.releaseRemaining(tasks[i:])
			}
			utils.Logger.Warn("scheduled task failed",
				zap.String("type", task.Type),
				zap.Int("attempt", task.Attempts),
			)
			if err := r.finishFailure(task); err != nil {
				return errors.Join(err, r.releaseRemaining(tasks[i:]))
			}
			continue
		}
		persistCtx, cancel := persistenceContext()
		err := r.repo.MarkDone(persistCtx, task.ID)
		cancel()
		if err != nil {
			return errors.Join(
				fmt.Errorf("mark task done: %w", err),
				r.releaseRemaining(tasks[i:]),
			)
		}
	}
	return nil
}

func (r *Runner) finishFailure(task db.ScheduledTask) error {
	persistCtx, cancel := persistenceContext()
	defer cancel()
	var err error
	if task.Attempts >= maxAttempts {
		err = r.repo.MarkFailed(persistCtx, task.ID, failureLabel)
	} else {
		err = r.repo.Retry(persistCtx, task.ID, time.Now().UTC().Add(retryDelay(task.Attempts)), failureLabel)
	}
	if err != nil {
		return fmt.Errorf("persist task failure: %w", err)
	}
	return nil
}

func (r *Runner) releaseRemaining(tasks []db.ScheduledTask) error {
	persistCtx, cancel := persistenceContext()
	defer cancel()
	var releaseErr error
	for _, task := range tasks {
		if err := r.repo.Release(persistCtx, task.ID); err != nil {
			releaseErr = errors.Join(releaseErr, fmt.Errorf("release task %s: %w", task.ID, err))
		}
	}
	return releaseErr
}

func retryDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	return retryBase * time.Duration(1<<(attempt-1))
}

func persistenceContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}
