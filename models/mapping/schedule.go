package mapping

import (
	"9itchi-schedule-api/models/api"
	"9itchi-schedule-api/models/db"
)

func TaskToResponse(task *db.ScheduledTask) api.TaskResponse {
	return api.TaskResponse{
		ID:        task.ID,
		Type:      task.Type,
		Payload:   task.Payload,
		RunAt:     task.RunAt,
		Status:    task.Status,
		Attempts:  task.Attempts,
		LastError: task.LastError,
		CreatedAt: task.CreatedAt,
		UpdatedAt: task.UpdatedAt,
	}
}
