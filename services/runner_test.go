package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"9itchi-schedule-api/core"
	"9itchi-schedule-api/models/db"
	"9itchi-schedule-api/services/mocks"

	"github.com/stretchr/testify/require"
)

func TestRunnerCompletesRetriesAndFailsAfterThreeAttempts(t *testing.T) {
	var done []string
	var retries []time.Time
	var failed []string
	repo := &mocks.ScheduleRepository{
		ClaimDueFunc: func(context.Context, int) ([]db.ScheduledTask, error) {
			return []db.ScheduledTask{
				{ID: "done", Type: core.TaskScrape},
				{ID: "retry", Type: core.TaskEmailDispatch, Attempts: 1},
				{ID: "failed", Type: core.TaskEmailDispatch, Attempts: 3},
			}, nil
		},
		MarkDoneFunc: func(_ context.Context, id string) error {
			done = append(done, id)
			return nil
		},
		RetryFunc: func(_ context.Context, id string, runAt time.Time, lastError string) error {
			require.Equal(t, "retry", id)
			require.Equal(t, failureLabel, lastError)
			retries = append(retries, runAt)
			return nil
		},
		MarkFailedFunc: func(_ context.Context, id, lastError string) error {
			require.Equal(t, "failed", id)
			require.Equal(t, failureLabel, lastError)
			failed = append(failed, id)
			return nil
		},
	}
	runner := NewRunner(repo, core.Handlers{
		core.TaskScrape: func(context.Context, map[string]any) error { return nil },
		core.TaskEmailDispatch: func(context.Context, map[string]any) error {
			return errors.New("peer unavailable")
		},
	})
	require.NoError(t, runner.RunOnce(context.Background()))
	require.Equal(t, []string{"done"}, done)
	require.Len(t, retries, 1)
	require.True(t, retries[0].After(time.Now()))
	require.Equal(t, []string{"failed"}, failed)
}

func TestRunnerReturnsClaimErrors(t *testing.T) {
	repo := &mocks.ScheduleRepository{
		ClaimDueFunc: func(context.Context, int) ([]db.ScheduledTask, error) {
			return nil, errors.New("db down")
		},
	}
	err := NewRunner(repo, nil).RunOnce(context.Background())
	require.ErrorContains(t, err, "claim due tasks")
}

func TestRunnerReleasesClaimsOnShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	released := 0
	repo := &mocks.ScheduleRepository{
		ClaimDueFunc: func(context.Context, int) ([]db.ScheduledTask, error) {
			return []db.ScheduledTask{{ID: "pending", Attempts: 1}}, nil
		},
		ReleaseFunc: func(_ context.Context, id string) error {
			require.Equal(t, "pending", id)
			released++
			return nil
		},
	}
	require.NoError(t, NewRunner(repo, nil).RunOnce(ctx))
	require.Equal(t, 1, released)
}

func TestRunnerReleasesUnprocessedClaimsWhenResultPersistenceFails(t *testing.T) {
	var released []string
	repo := &mocks.ScheduleRepository{
		ClaimDueFunc: func(context.Context, int) ([]db.ScheduledTask, error) {
			return []db.ScheduledTask{
				{ID: "first", Type: core.TaskScrape},
				{ID: "second", Type: core.TaskScrape},
			}, nil
		},
		MarkDoneFunc: func(context.Context, string) error {
			return errors.New("database unavailable")
		},
		ReleaseFunc: func(_ context.Context, id string) error {
			released = append(released, id)
			return nil
		},
	}
	runner := NewRunner(repo, core.Handlers{
		core.TaskScrape: func(context.Context, map[string]any) error { return nil },
	})
	require.ErrorContains(t, runner.RunOnce(context.Background()), "mark task done")
	require.Equal(t, []string{"first", "second"}, released)
}

func TestRunnerAttemptsAllReleasesAfterOneReleaseFails(t *testing.T) {
	var released []string
	repo := &mocks.ScheduleRepository{
		ClaimDueFunc: func(context.Context, int) ([]db.ScheduledTask, error) {
			return []db.ScheduledTask{{ID: "first"}, {ID: "second"}}, nil
		},
		ReleaseFunc: func(_ context.Context, id string) error {
			released = append(released, id)
			if id == "first" {
				return errors.New("database unavailable")
			}
			return nil
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := NewRunner(repo, nil).RunOnce(ctx)
	require.ErrorContains(t, err, "release task first")
	require.Equal(t, []string{"first", "second"}, released)
}
