package db

import "time"

// ScheduledTask maps table scheduled_tasks.
type ScheduledTask struct {
	ID        string         `db:"id" json:"id"`
	Type      string         `db:"type" json:"type"`
	Payload   map[string]any `db:"payload" json:"payload"`
	RunAt     time.Time      `db:"run_at" json:"run_at"`
	Status    string         `db:"status" json:"status"`
	Attempts  int            `db:"attempts" json:"attempts"`
	LastError *string        `db:"last_error" json:"last_error,omitempty"`
	CreatedAt time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt time.Time      `db:"updated_at" json:"updated_at"`
}
