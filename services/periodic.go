package services

import (
	"context"
	"time"

	"9itchi-schedule-api/pkg/job"
	"9itchi-schedule-api/pkg/notification"
	"9itchi-schedule-api/utils"
)

// cleanupEvery is how often expired offers are removed (« nettoyage chaque nuit »).
const cleanupEvery = 24 * time.Hour

// logoFillEvery is how often job-api is asked for missing company logos, logoFillLimit companies at a time.
const (
	logoFillEvery = time.Hour
	logoFillLimit = 20
)

// booksAutoPublishEvery is how often job-api is asked to publish the PFE books it has read.
const booksAutoPublishEvery = time.Hour

// nudgesEvery is how often notification-api is asked for the activation nudges (in the daytime window only): they
// are sent once per student, so more often only adds calls.
const nudgesEvery = time.Hour

// JobAPI is what the periodic work needs from job-api.
type JobAPI interface {
	RunDueSources(ctx context.Context) error
	CleanupExpired(ctx context.Context) error
	SendClosingAlerts(ctx context.Context) error
	SendMatchAlerts(ctx context.Context) error
	FillLogos(ctx context.Context, limit int) (job.LogoFill, error)
	AutoPublishBooks(ctx context.Context) (job.BooksAutoPublish, error)
}

// PaymentsAPI is what the periodic work needs from payments-api.
type PaymentsAPI interface {
	SendRenewalReminders(ctx context.Context) error
	ExpirePending(ctx context.Context) error
}

// ResumeAPI is what the periodic work needs from resume-api.
type ResumeAPI interface {
	SendTips(ctx context.Context) error
}

// NotificationAPI is what the periodic work needs from notification-api.
type NotificationAPI interface {
	SendActivationNudges(ctx context.Context) (notification.ActivationNudges, error)
}

// Renewal reminders and alerts become emails: they are only asked for during the day in Tunis (UTC+1 all year), from
// reminderFrom to reminderUntil o'clock.
const (
	reminderFrom  = 8
	reminderUntil = 20
)

var tunis = time.FixedZone("Africa/Tunis", 3600)

// Periodic starts the offer collection every interval (job-api runs the sources that are due), the cleanup once a day,
// and, every interval of the day, the renewal reminders (payments-api reminds each subscription once per period) and
// the alerts of job-api (a saved offer that closes soon is reminded once, a student is told about new offers once a
// day at most) and the CV tips of resume-api (once a week at most) and the activation nudges of notification-api (each
// once per student). Several instances may run it: job-api claims each source and each alert once, payments-api each
// subscription once, notification-api each nudge once, and the cleanup can run twice harmlessly.
type Periodic struct {
	jobs          JobAPI
	payments      PaymentsAPI     // nil: no reminders
	resumes       ResumeAPI       // nil: no CV tips
	notifications NotificationAPI // nil: no activation nudges
	now           func() time.Time
	lastCleanup   time.Time
	lastLogos     time.Time
	lastBooks     time.Time
	lastNudges    time.Time
}

func NewPeriodic(jobs JobAPI, payments PaymentsAPI, resumes ResumeAPI, notifications NotificationAPI) *Periodic {
	return &Periodic{jobs: jobs, payments: payments, resumes: resumes, notifications: notifications, now: time.Now}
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

// Tick starts the due collections, the reminders and alerts during the day, and the cleanup when the last one is a day old.
// Failures are logged and retried next tick.
func (p *Periodic) Tick(ctx context.Context) {
	if err := p.jobs.RunDueSources(ctx); err != nil {
		utils.Logger.Logger.Warnw("start due collections", "error", err)
	}
	p.remind(ctx)
	p.expirePayments(ctx)
	p.fillLogos(ctx)
	p.autoPublishBooks(ctx)
	if p.now().Sub(p.lastCleanup) < cleanupEvery {
		return
	}
	if err := p.jobs.CleanupExpired(ctx); err != nil {
		utils.Logger.Logger.Warnw("clean up expired offers", "error", err)
		return
	}
	p.lastCleanup = p.now()
}

// remind asks for the renewal reminders and the alerts, unless it is night in Tunis: nobody wants that email at
// 3 a.m., and the next tick of the morning takes what the night left. Each is asked for on its own: one that fails
// does not hold back the others.
func (p *Periodic) remind(ctx context.Context) {
	if h := p.now().In(tunis).Hour(); h < reminderFrom || h >= reminderUntil {
		return
	}
	if p.payments != nil {
		if err := p.payments.SendRenewalReminders(ctx); err != nil {
			utils.Logger.Logger.Warnw("send renewal reminders", "error", err)
		}
	}
	if err := p.jobs.SendClosingAlerts(ctx); err != nil {
		utils.Logger.Logger.Warnw("send closing alerts", "error", err)
	}
	if err := p.jobs.SendMatchAlerts(ctx); err != nil {
		utils.Logger.Logger.Warnw("send match alerts", "error", err)
	}
	if p.resumes != nil {
		if err := p.resumes.SendTips(ctx); err != nil {
			utils.Logger.Logger.Warnw("send cv tips", "error", err)
		}
	}
	if p.notifications != nil && p.now().Sub(p.lastNudges) >= nudgesEvery {
		// Stamped before the call: a failure is asked again in an hour, not at every tick.
		p.lastNudges = p.now()
		res, err := p.notifications.SendActivationNudges(ctx)
		if err != nil {
			utils.Logger.Logger.Warnw("send activation nudges", "error", err)
		} else if res.NoCV+res.EasyApply > 0 {
			utils.Logger.Logger.Infow("send activation nudges", "no_cv", res.NoCV, "easy_apply", res.EasyApply)
		}
	}
}

// expirePayments asks payments-api to fail the payments left unpaid, day and night: no email goes out of it, and the
// failure report should not wait for the morning. A failure is tried again next tick.
func (p *Periodic) expirePayments(ctx context.Context) {
	if p.payments == nil {
		return
	}
	if err := p.payments.ExpirePending(ctx); err != nil {
		utils.Logger.Logger.Warnw("expire pending payments", "error", err)
	}
}

// fillLogos asks job-api for missing company logos once an hour, day and night. A failure is tried again next tick.
func (p *Periodic) fillLogos(ctx context.Context) {
	if p.now().Sub(p.lastLogos) < logoFillEvery {
		return
	}
	res, err := p.jobs.FillLogos(ctx, logoFillLimit)
	if err != nil {
		utils.Logger.Logger.Warnw("fill company logos", "error", err)
		return
	}
	p.lastLogos = p.now()
	utils.Logger.Logger.Infow("fill company logos", "started", res.Started)
}

// autoPublishBooks asks job-api to publish the read PFE books once an hour, day and night. A failure is tried again
// next tick.
func (p *Periodic) autoPublishBooks(ctx context.Context) {
	if p.now().Sub(p.lastBooks) < booksAutoPublishEvery {
		return
	}
	res, err := p.jobs.AutoPublishBooks(ctx)
	if err != nil {
		utils.Logger.Logger.Warnw("auto-publish books", "error", err)
		return
	}
	p.lastBooks = p.now()
	utils.Logger.Logger.Infow("auto-publish books", "started", res.Started)
}
