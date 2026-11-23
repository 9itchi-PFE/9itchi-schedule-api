package services

import (
	"9itchi-schedule-api/pkg/email"
	"9itchi-schedule-api/pkg/job"
	"9itchi-schedule-api/repositories"
	"9itchi-schedule-api/utils"
)

// Services holds service implementations and the peer clients they call.
type Services struct {
	Schedule ScheduleService
	Clients  *Clients
}

// Clients holds one HTTP client per peer service (singletons, 50s timeout).
type Clients struct {
	Email *email.Client
	Job   *job.Client
}

func InitServices(config utils.AppConfig, repos *repositories.Repositories) *Services {
	return &Services{
		Schedule: NewScheduleService(repos.Schedule),
		Clients: &Clients{
			Email: email.New(config.EmailAPIURL, config.InternalAPIKey),
			Job:   job.New(config.JobAPIURL, config.InternalAPIKey),
		},
	}
}
