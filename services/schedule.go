package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"9itchi-schedule-api/core"
	"9itchi-schedule-api/models"
	"9itchi-schedule-api/models/api"
	"9itchi-schedule-api/models/db"
	"9itchi-schedule-api/models/mapping"
	"9itchi-schedule-api/repositories"
	"9itchi-schedule-api/utils"

	"go.uber.org/zap"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
	maxPayloadBytes = 16 * 1024
	maxPage         = 1_000_000
)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

var taskTypes = map[string]bool{
	core.TaskEmailDispatch: true,
	core.TaskJobCleanup:    true,
	core.TaskScrape:        true,
}

var taskStatuses = map[string]bool{
	"pending": true,
	"running": true,
	"done":    true,
	"failed":  true,
}

// ScheduleService holds task validation and orchestration. Handlers stay thin.
type ScheduleService interface {
	CreateTask(ctx context.Context, req api.CreateTaskRequest) (*api.TaskResponse, *models.ApiError)
	CancelTask(ctx context.Context, id string) (*api.CancelTaskResponse, *models.ApiError)
	ListTasks(ctx context.Context, q api.ListTasksQuery) (*api.TaskListResponse, *models.ApiError)
	RunScraper(ctx context.Context, source string) (*api.TaskResponse, *models.ApiError)
}

type scheduleService struct {
	repo repositories.ScheduleRepository
}

func NewScheduleService(repo repositories.ScheduleRepository) ScheduleService {
	return &scheduleService{repo: repo}
}

func (s *scheduleService) CreateTask(ctx context.Context, req api.CreateTaskRequest) (*api.TaskResponse, *models.ApiError) {
	if !taskTypes[req.Type] {
		return nil, badRequest("invalid task type")
	}
	if req.RunAt.IsZero() {
		return nil, badRequest("run_at is required")
	}
	if req.Payload == nil {
		req.Payload = map[string]any{}
	}
	encoded, err := json.Marshal(req.Payload)
	if err != nil || len(encoded) > maxPayloadBytes {
		return nil, badRequest("payload must be a JSON object no larger than 16 KB")
	}
	if req.Type == core.TaskEmailDispatch {
		emailID, ok := req.Payload["email_id"].(string)
		if !ok || !uuidRe.MatchString(emailID) {
			return nil, badRequest("email_dispatch requires a valid email_id")
		}
	}
	if req.Type == core.TaskScrape {
		source, ok := req.Payload["source"].(string)
		if !ok || strings.TrimSpace(source) == "" || len(source) > 100 {
			return nil, badRequest("scrape requires a source of at most 100 characters")
		}
	}
	task, err := s.repo.Create(ctx, &db.ScheduledTask{
		Type:    req.Type,
		Payload: req.Payload,
		RunAt:   req.RunAt.UTC(),
	})
	if err != nil {
		return nil, serviceError("create task", err)
	}
	response := mapping.TaskToResponse(task)
	return &response, nil
}

func (s *scheduleService) CancelTask(ctx context.Context, id string) (*api.CancelTaskResponse, *models.ApiError) {
	if !uuidRe.MatchString(id) {
		return nil, badRequest("invalid task id")
	}
	if err := s.repo.Cancel(ctx, id); err != nil {
		return nil, serviceError("cancel task", err)
	}
	return &api.CancelTaskResponse{Cancelled: true}, nil
}

func (s *scheduleService) ListTasks(ctx context.Context, q api.ListTasksQuery) (*api.TaskListResponse, *models.ApiError) {
	if q.Status != "" && !taskStatuses[q.Status] {
		return nil, badRequest("invalid task status")
	}
	page, size := q.Page, q.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = defaultPageSize
	}
	if size > maxPageSize {
		size = maxPageSize
	}
	if page > maxPage {
		return nil, badRequest("page is too large")
	}
	tasks, err := s.repo.List(ctx, q.Status, size, (page-1)*size)
	if err != nil {
		return nil, internalError("list tasks", err)
	}
	total, err := s.repo.Count(ctx, q.Status)
	if err != nil {
		return nil, internalError("count tasks", err)
	}
	items := make([]api.TaskResponse, 0, len(tasks))
	for i := range tasks {
		items = append(items, mapping.TaskToResponse(&tasks[i]))
	}
	return &api.TaskListResponse{Items: items, Total: total, Page: page, PageSize: size}, nil
}

func (s *scheduleService) RunScraper(ctx context.Context, source string) (*api.TaskResponse, *models.ApiError) {
	source = strings.TrimSpace(source)
	if source == "" || len(source) > 100 {
		return nil, badRequest("invalid scraper source")
	}
	return s.CreateTask(ctx, api.CreateTaskRequest{
		Type:    core.TaskScrape,
		Payload: map[string]any{"source": source},
		RunAt:   time.Now().UTC(),
	})
}

func badRequest(message string) *models.ApiError {
	return &models.ApiError{Code: http.StatusBadRequest, Error: errors.New(message)}
}

func serviceError(operation string, err error) *models.ApiError {
	if errors.Is(err, repositories.ErrNotFound) {
		return &models.ApiError{Code: http.StatusNotFound, Error: errors.New("task not found or no longer pending")}
	}
	if errors.Is(err, repositories.ErrConflict) {
		return &models.ApiError{Code: http.StatusConflict, Error: errors.New("task conflict")}
	}
	return internalError(operation, err)
}

func internalError(operation string, err error) *models.ApiError {
	utils.Logger.Error(operation+" failed", zap.Error(err))
	return &models.ApiError{Code: http.StatusInternalServerError, Error: errors.New("internal server error")}
}
