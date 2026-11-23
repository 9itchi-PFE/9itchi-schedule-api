package api

import "time"

type CreateTaskRequest struct {
	Type    string         `json:"type" binding:"required"`
	Payload map[string]any `json:"payload"`
	RunAt   time.Time      `json:"run_at" binding:"required"`
}

type ListTasksQuery struct {
	Status   string
	Page     int
	PageSize int
}

type TaskResponse struct {
	ID        string         `json:"id"`
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	RunAt     time.Time      `json:"run_at"`
	Status    string         `json:"status"`
	Attempts  int            `json:"attempts"`
	LastError *string        `json:"last_error,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type TaskListResponse struct {
	Items    []TaskResponse `json:"items"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

type CancelTaskResponse struct {
	Cancelled bool `json:"cancelled"`
}
