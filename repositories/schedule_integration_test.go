//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"9itchi-schedule-api/models/db"

	"github.com/stretchr/testify/require"
)

func TestClaimDueAndRetryTask(t *testing.T) {
	repo := NewScheduleRepository(newTestStore(t))
	ctx := context.Background()
	task, err := repo.Create(ctx, &db.ScheduledTask{
		Type: "job_cleanup", Payload: map[string]any{}, RunAt: time.Now().Add(-time.Minute),
	})
	require.NoError(t, err)

	claimed, err := repo.ClaimDue(ctx, 10)
	require.NoError(t, err)
	require.Len(t, claimed, 1)
	require.Equal(t, task.ID, claimed[0].ID)
	require.Equal(t, "running", claimed[0].Status)
	require.Equal(t, 1, claimed[0].Attempts)

	require.NoError(t, repo.Retry(ctx, task.ID, time.Now().Add(-time.Second), "temporary failure"))
	claimed, err = repo.ClaimDue(ctx, 10)
	require.NoError(t, err)
	require.Len(t, claimed, 1)
	require.Equal(t, 2, claimed[0].Attempts)
	require.NoError(t, repo.MarkFailed(ctx, task.ID, "terminal failure"))

	claimed, err = repo.ClaimDue(ctx, 10)
	require.NoError(t, err)
	require.Empty(t, claimed)
}

func TestCancelOnlyDeletesPendingTask(t *testing.T) {
	repo := NewScheduleRepository(newTestStore(t))
	ctx := context.Background()
	task, err := repo.Create(ctx, &db.ScheduledTask{
		Type: "scrape", Payload: map[string]any{"source": "test"}, RunAt: time.Now().Add(time.Hour),
	})
	require.NoError(t, err)
	require.NoError(t, repo.Cancel(ctx, task.ID))
	require.ErrorIs(t, repo.Cancel(ctx, task.ID), ErrNotFound)
}
