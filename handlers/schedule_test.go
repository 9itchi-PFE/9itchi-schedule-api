package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"9itchi-schedule-api/models"
	"9itchi-schedule-api/models/api"
	"9itchi-schedule-api/services/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCreateTaskHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var got api.CreateTaskRequest
	svc := &mocks.ScheduleService{
		CreateTaskFunc: func(_ context.Context, req api.CreateTaskRequest) (*api.TaskResponse, *models.ApiError) {
			got = req
			return &api.TaskResponse{ID: "task-id", Type: req.Type, Status: "pending"}, nil
		},
	}
	r := gin.New()
	r.POST("/internal/schedules", CreateTask(svc))
	req := httptest.NewRequest(http.MethodPost, "/internal/schedules", strings.NewReader(
		`{"type":"job_cleanup","run_at":"2026-01-01T00:00:00Z"}`,
	))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.Equal(t, "job_cleanup", got.Type)
	require.Equal(t, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), got.RunAt)

	req = httptest.NewRequest(http.MethodPost, "/internal/schedules", strings.NewReader(`{`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
