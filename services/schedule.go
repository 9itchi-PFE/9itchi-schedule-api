package services

import (
	"context"

	"9itchi-schedule-api/models"
	"9itchi-schedule-api/models/api"
	"9itchi-schedule-api/repositories"
)

// ScheduleService holds all business logic for schedule. Handlers stay thin.
type ScheduleService interface {
	// POST /internal/schedules: register a task (e.g. scheduled email)
	CreateTask(ctx context.Context, req api.CreateTaskRequest) (any, *models.ApiError)
	// DELETE /internal/schedules/:id: cancel a task
	CancelTask(ctx context.Context, id string) (any, *models.ApiError)
	// GET /admin/schedules: task queue state
	ListTasks(ctx context.Context, userID string) (any, *models.ApiError)
	// POST /admin/scrapers/:source/run: trigger an aggregation source now
	RunScraper(ctx context.Context, userID string, source string) (any, *models.ApiError)
}

type scheduleService struct {
	repo repositories.ScheduleRepository
}

func NewScheduleService(repo repositories.ScheduleRepository) ScheduleService {
	return &scheduleService{repo: repo}
}

func (s *scheduleService) CreateTask(_ context.Context, _ api.CreateTaskRequest) (any, *models.ApiError) {
	return nil, models.NotImplemented()
}

func (s *scheduleService) CancelTask(_ context.Context, _ string) (any, *models.ApiError) {
	return nil, models.NotImplemented()
}

func (s *scheduleService) ListTasks(_ context.Context, _ string) (any, *models.ApiError) {
	return nil, models.NotImplemented()
}

func (s *scheduleService) RunScraper(_ context.Context, _ string, _ string) (any, *models.ApiError) {
	return nil, models.NotImplemented()
}
