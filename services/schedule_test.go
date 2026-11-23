package services

import (
	"context"
	"net/http"
	"testing"
	"time"

	"9itchi-schedule-api/core"
	"9itchi-schedule-api/models/api"
	"9itchi-schedule-api/models/db"
	"9itchi-schedule-api/services/mocks"

	"github.com/stretchr/testify/require"
)

const testEmailID = "11111111-1111-1111-1111-111111111111"

func TestCreateTaskValidatesTypeSpecificPayload(t *testing.T) {
	called := false
	repo := &mocks.ScheduleRepository{
		CreateFunc: func(_ context.Context, task *db.ScheduledTask) (*db.ScheduledTask, error) {
			called = true
			return task, nil
		},
	}
	svc := NewScheduleService(repo)
	_, apiErr := svc.CreateTask(context.Background(), api.CreateTaskRequest{
		Type: core.TaskEmailDispatch, Payload: map[string]any{"email_id": "invalid"}, RunAt: time.Now(),
	})
	require.Equal(t, http.StatusBadRequest, apiErr.Code)
	require.False(t, called)
}

func TestCreateTaskSuccess(t *testing.T) {
	runAt := time.Now().UTC().Truncate(time.Second)
	repo := &mocks.ScheduleRepository{
		CreateFunc: func(_ context.Context, task *db.ScheduledTask) (*db.ScheduledTask, error) {
			require.Equal(t, core.TaskEmailDispatch, task.Type)
			require.Equal(t, testEmailID, task.Payload["email_id"])
			task.ID, task.Status, task.CreatedAt, task.UpdatedAt = "id", "pending", runAt, runAt
			return task, nil
		},
	}
	result, apiErr := NewScheduleService(repo).CreateTask(context.Background(), api.CreateTaskRequest{
		Type: core.TaskEmailDispatch, Payload: map[string]any{"email_id": testEmailID}, RunAt: runAt,
	})
	require.Nil(t, apiErr)
	require.Equal(t, "pending", result.Status)
	require.Equal(t, "id", result.ID)
}
