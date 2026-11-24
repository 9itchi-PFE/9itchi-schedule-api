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

// PaymentsAPI is what the periodic work needs from payments-api.
type PaymentsAPI interface {
	SendRenewalReminders(ctx context.Context) error
}

// Renewal reminders become emails: they are only asked for during the day in Tunis (UTC+1 all year), from
// reminderFrom to reminderUntil o'clock.
const (
	reminderFrom  = 8
	reminderUntil = 20
)

var tunis = time.FixedZone("Africa/Tunis", 3600)

// Periodic starts the offer collection every interval (job-api runs the sources that are due), the cleanup once a day,
// and the renewal reminders every interval of the day (payments-api reminds each subscription once per period).
// Several instances may run it: job-api claims each source once, payments-api each subscription once, and the cleanup
// can run twice harmlessly.
type Periodic struct {
	jobs        JobAPI
	payments    PaymentsAPI // nil: no reminders
	now         func() time.Time
	lastCleanup time.Time
}

func NewPeriodic(jobs JobAPI, payments PaymentsAPI) *Periodic {
	return &Periodic{jobs: jobs, payments: payments, now: time.Now}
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

// Tick starts the due collections, the renewal reminders during the day, and the cleanup when the last one is a day old.
// Failures are logged and retried next tick.
func (p *Periodic) Tick(ctx context.Context) {
	if err := p.jobs.RunDueSources(ctx); err != nil {
		utils.Logger.Logger.Warnw("start due collections", "error", err)
	}
	p.remind(ctx)
	if p.now().Sub(p.lastCleanup) < cleanupEvery {
		return
	}
	if err := p.jobs.CleanupExpired(ctx); err != nil {
		utils.Logger.Logger.Warnw("clean up expired offers", "error", err)
		return
	}
	p.lastCleanup = p.now()
}

// remind asks for the renewal reminders, unless it is night in Tunis: nobody wants that email at 3 a.m., and the
// next tick of the morning takes what the night left.
func (p *Periodic) remind(ctx context.Context) {
	if p.payments == nil {
		return
	}
	if h := p.now().In(tunis).Hour(); h < reminderFrom || h >= reminderUntil {
		return
	}
	if err := p.payments.SendRenewalReminders(ctx); err != nil {
		utils.Logger.Logger.Warnw("send renewal reminders", "error", err)
	}
}
