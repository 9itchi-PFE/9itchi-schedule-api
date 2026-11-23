package services

import (
	"context"
	"errors"

	"9itchi-schedule-api/core"
	"9itchi-schedule-api/pkg/email"
	"9itchi-schedule-api/pkg/job"
	"9itchi-schedule-api/repositories"
	"9itchi-schedule-api/utils"
)

// Services holds service implementations and the peer clients they call.
type Services struct {
	Schedule ScheduleService
	Runner   *Runner
	Clients  *Clients
}

// Clients holds one HTTP client per peer service (singletons, 50s timeout).
type Clients struct {
	Email *email.Client
	Job   *job.Client
}

func InitServices(config utils.AppConfig, repos *repositories.Repositories) *Services {
	clients := &Clients{
		Email: email.New(config.EmailAPIURL, config.InternalAPIKey),
		Job:   job.New(config.JobAPIURL, config.InternalAPIKey),
	}
	handlers := core.Handlers{
		core.TaskEmailDispatch: func(ctx context.Context, payload map[string]any) error {
			emailID, ok := payload["email_id"].(string)
			if !ok {
				return errors.New("email_id is missing")
			}
			return clients.Email.Dispatch(ctx, emailID)
		},
		core.TaskJobCleanup: func(ctx context.Context, _ map[string]any) error {
			return clients.Job.CleanupExpired(ctx)
		},
		core.TaskScrape: func(context.Context, map[string]any) error {
			return nil
		},
	}
	return &Services{
		Schedule: NewScheduleService(repos.Schedule),
		Runner:   NewRunner(repos.Schedule, handlers),
		Clients:  clients,
	}
}
