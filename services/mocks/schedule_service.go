package mocks

import (
	"context"

	"9itchi-schedule-api/models"
	"9itchi-schedule-api/models/api"
)

type ScheduleService struct {
	CreateTaskFunc func(context.Context, api.CreateTaskRequest) (*api.TaskResponse, *models.ApiError)
	CancelTaskFunc func(context.Context, string) (*api.CancelTaskResponse, *models.ApiError)
	ListTasksFunc  func(context.Context, api.ListTasksQuery) (*api.TaskListResponse, *models.ApiError)
	RunScraperFunc func(context.Context, string) (*api.TaskResponse, *models.ApiError)
}

func (m *ScheduleService) CreateTask(ctx context.Context, req api.CreateTaskRequest) (*api.TaskResponse, *models.ApiError) {
	return m.CreateTaskFunc(ctx, req)
}

func (m *ScheduleService) CancelTask(ctx context.Context, id string) (*api.CancelTaskResponse, *models.ApiError) {
	return m.CancelTaskFunc(ctx, id)
}

func (m *ScheduleService) ListTasks(ctx context.Context, q api.ListTasksQuery) (*api.TaskListResponse, *models.ApiError) {
	return m.ListTasksFunc(ctx, q)
}

func (m *ScheduleService) RunScraper(ctx context.Context, source string) (*api.TaskResponse, *models.ApiError) {
	return m.RunScraperFunc(ctx, source)
}
