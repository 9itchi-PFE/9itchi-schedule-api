package core

import "context"

// Task types dispatched by the scheduler loop.
const (
	TaskDispatchEmail  = "dispatch_email"
	TaskRunScraper     = "run_scraper"
	TaskCleanupExpired = "cleanup_expired_jobs"
)

// Handlers maps task type to its executor (map dispatch, no switch chains).
type Handlers map[string]func(ctx context.Context, payload map[string]any) error
