package services

import (
	"context"
	"time"

	"9itchi-schedule-api/utils"
)

// cleanupEvery is how often expired offers are removed (« nettoyage chaque nuit »).
const cleanupEvery = 24 * time.Hour

// JobAPI is what the periodic work needs from job-api.
type JobAPI interface {
	RunDueSources(ctx context.Context) error
	CleanupExpired(ctx context.Context) error
}

// Periodic starts the offer collection every interval (job-api runs the sources that are due) and the cleanup once a day.
// Several instances may run it: job-api claims each source once, and the cleanup can run twice harmlessly.
type Periodic struct {
	jobs        JobAPI
	now         func() time.Time
	lastCleanup time.Time
}

func NewPeriodic(jobs JobAPI) *Periodic {
	return &Periodic{jobs: jobs, now: time.Now}
}

// Run ticks until ctx is cancelled; the first tick is immediate.
func (p *Periodic) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		p.Tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Tick starts the due collections, and the cleanup when the last one is a day old. Failures are logged and retried next tick.
func (p *Periodic) Tick(ctx context.Context) {
	if err := p.jobs.RunDueSources(ctx); err != nil {
		utils.Logger.Logger.Warnw("start due collections", "error", err)
	}
	if p.now().Sub(p.lastCleanup) < cleanupEvery {
		return
	}
	if err := p.jobs.CleanupExpired(ctx); err != nil {
		utils.Logger.Logger.Warnw("clean up expired offers", "error", err)
		return
	}
	p.lastCleanup = p.now()
}
