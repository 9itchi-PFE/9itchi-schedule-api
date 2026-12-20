package services

import (
	"context"
	"errors"

	"9itchi-schedule-api/core"
	"9itchi-schedule-api/pkg/email"
	"9itchi-schedule-api/pkg/job"
	"9itchi-schedule-api/pkg/notification"
	"9itchi-schedule-api/pkg/payments"
	"9itchi-schedule-api/pkg/resume"
	"9itchi-schedule-api/repositories"
	"9itchi-schedule-api/utils"
)

// Services holds service implementations and the peer clients they call.
type Services struct {
	Schedule ScheduleService
	Runner   *Runner
	Periodic *Periodic
	Clients  *Clients
}

// Clients holds one HTTP client per peer service (singletons, 50s timeout).
type Clients struct {
	Email        *email.Client
	Job          *job.Client
	Payments     *payments.Client
	Resume       *resume.Client
	Notification *notification.Client
}

func InitServices(config utils.AppConfig, repos *repositories.Repositories) *Services {
	clients := &Clients{
		Email:        email.New(config.EmailAPIURL, config.InternalAPIKey),
		Job:          job.New(config.JobAPIURL, config.InternalAPIKey),
		Payments:     payments.New(config.PaymentsAPIURL, config.InternalAPIKey),
		Resume:       resume.New(config.ResumeAPIURL, config.InternalAPIKey),
		Notification: notification.New(config.NotificationAPIURL, config.InternalAPIKey),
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
		// A scrape task (POST /admin/scrapers/:source/run) starts the due collections; job-api decides which sources run.
		core.TaskScrape: func(ctx context.Context, _ map[string]any) error {
			return clients.Job.RunDueSources(ctx)
		},
	}
	return &Services{
		Schedule: NewScheduleService(repos.Schedule),
		Runner:   NewRunner(repos.Schedule, handlers),
		Periodic: NewPeriodic(clients.Job, clients.Payments, clients.Resume, clients.Notification),
		Clients:  clients,
	}
}
