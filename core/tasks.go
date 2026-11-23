package core

import "context"

// Task types dispatched by the scheduler loop.
const (
	TaskEmailDispatch = "email_dispatch"
	TaskJobCleanup    = "job_cleanup"
	TaskScrape        = "scrape"
)

// Handlers maps task type to its executor (map dispatch, no switch chains).
type Handlers map[string]func(ctx context.Context, payload map[string]any) error
