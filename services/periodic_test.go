package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"9itchi-schedule-api/pkg/job"
	"9itchi-schedule-api/pkg/notification"
)

type fakeJobAPI struct {
	due, cleanups    int
	closing, matches int
	dueErr           error
	cleanErr         error
	closingErr       error
	logos, logoLimit int
	logosErr         error
	books            int
	booksErr         error
}

func (f *fakeJobAPI) RunDueSources(context.Context) error  { f.due++; return f.dueErr }
func (f *fakeJobAPI) CleanupExpired(context.Context) error { f.cleanups++; return f.cleanErr }
func (f *fakeJobAPI) SendClosingAlerts(context.Context) error {
	f.closing++
	return f.closingErr
}
func (f *fakeJobAPI) SendMatchAlerts(context.Context) error { f.matches++; return nil }
func (f *fakeJobAPI) FillLogos(_ context.Context, limit int) (job.LogoFill, error) {
	f.logos++
	f.logoLimit = limit
	return job.LogoFill{Started: true}, f.logosErr
}
func (f *fakeJobAPI) AutoPublishBooks(context.Context) (job.BooksAutoPublish, error) {
	f.books++
	return job.BooksAutoPublish{Started: true}, f.booksErr
}

func TestPeriodicTick(t *testing.T) {
	now := time.Date(2026, 11, 24, 3, 0, 0, 0, time.UTC)
	jobs := &fakeJobAPI{}
	p := &Periodic{jobs: jobs, now: func() time.Time { return now }}
	p.Tick(context.Background())
	p.Tick(context.Background())
	assert.Equal(t, 2, jobs.due, "collections every tick")
	assert.Equal(t, 1, jobs.cleanups, "cleanup once a day")

	now = now.Add(25 * time.Hour)
	jobs.dueErr = errors.New("job-api down")
	p.Tick(context.Background())
	assert.Equal(t, 2, jobs.cleanups, "a failed collection does not stop the cleanup")

	now = now.Add(25 * time.Hour)
	jobs.cleanErr = errors.New("down")
	p.Tick(context.Background())
	p.Tick(context.Background())
	assert.Equal(t, 4, jobs.cleanups, "a failed cleanup is tried again next tick")
}

func TestPeriodicRunStops(t *testing.T) {
	jobs := &fakeJobAPI{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { NewPeriodic(jobs, nil, nil, nil).Run(ctx, time.Hour); close(done) }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run must stop when its context is cancelled")
	}
	assert.Equal(t, 1, jobs.due, "the first tick is immediate")
}

type fakePaymentsAPI struct {
	calls, expires int
	err, expireErr error
}

func (f *fakePaymentsAPI) SendRenewalReminders(context.Context) error { f.calls++; return f.err }
func (f *fakePaymentsAPI) ExpirePending(context.Context) error        { f.expires++; return f.expireErr }

func TestPeriodicRenewalReminders(t *testing.T) {
	// 09:00 UTC is 10:00 in Tunis.
	now := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	jobs, pay := &fakeJobAPI{}, &fakePaymentsAPI{}
	p := &Periodic{jobs: jobs, payments: pay, now: func() time.Time { return now }}

	p.Tick(context.Background())
	p.Tick(context.Background())
	assert.Equal(t, 2, pay.calls, "asked every tick of the day: payments-api reminds each subscription once")
	assert.Equal(t, 2, pay.expires, "abandoned payments asked every tick of the day: payments-api fails each once")

	for _, hour := range []struct {
		utc  int
		want bool
		why  string
	}{
		{6, false, "07:00 in Tunis: too early"},
		{7, true, "08:00 in Tunis: the day starts"},
		{18, true, "19:00 in Tunis"},
		{19, false, "20:00 in Tunis: the day is over"},
		{1, false, "02:00 in Tunis: night"},
	} {
		pay.calls, pay.expires = 0, 0
		now = time.Date(2026, 11, 24, hour.utc, 30, 0, 0, time.UTC)
		p.Tick(context.Background())
		assert.Equal(t, hour.want, pay.calls == 1, hour.why)
		assert.Equal(t, 1, pay.expires, "abandoned payments are failed day and night: "+hour.why)
	}

	// payments-api down: logged, the collection still starts, and the next tick asks again.
	now = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	pay.calls, pay.err = 0, errors.New("payments-api down")
	before := jobs.due
	p.Tick(context.Background())
	p.Tick(context.Background())
	assert.Equal(t, 2, pay.calls)
	assert.Equal(t, before+2, jobs.due)
	assert.Equal(t, 3, pay.expires, "expiry is asked even when the reminders fail")

	// expire-pending down: logged, the others still go.
	pay.calls, pay.expires, pay.err, pay.expireErr = 0, 0, nil, errors.New("expire down")
	p.Tick(context.Background())
	assert.Equal(t, 1, pay.calls)
	assert.Equal(t, 1, pay.expires)

	// Without a payments client nothing is asked and nothing breaks.
	(&Periodic{jobs: jobs, now: func() time.Time { return now }}).Tick(context.Background())
}

func TestPeriodicAlerts(t *testing.T) {
	// 09:00 UTC is 10:00 in Tunis.
	now := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	jobs, pay := &fakeJobAPI{}, &fakePaymentsAPI{err: errors.New("payments-api down")}
	p := &Periodic{jobs: jobs, payments: pay, now: func() time.Time { return now }}

	p.Tick(context.Background())
	p.Tick(context.Background())
	assert.Equal(t, 2, jobs.closing, "asked every tick of the day: job-api reminds each saved offer once")
	assert.Equal(t, 2, jobs.matches, "job-api tells a student once a day at most; reminders that fail do not hold the alerts back")

	// One alert that fails does not hold back the other.
	jobs.closingErr = errors.New("job-api down")
	p.Tick(context.Background())
	assert.Equal(t, 3, jobs.matches)

	// At night nothing is asked, with or without a payments client.
	now = time.Date(2026, 11, 24, 1, 0, 0, 0, time.UTC)
	p.Tick(context.Background())
	(&Periodic{jobs: jobs, now: func() time.Time { return now }}).Tick(context.Background())
	assert.Equal(t, 3, jobs.closing)
	assert.Equal(t, 3, jobs.matches)

	// Without a payments client the alerts are still asked for during the day.
	now = time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	(&Periodic{jobs: jobs, now: func() time.Time { return now }}).Tick(context.Background())
	assert.Equal(t, 4, jobs.matches)

	// The CV tips are asked for at the same ticks of the day, and never at night.
	tips := &fakeResumeAPI{err: errors.New("resume-api down")}
	p = &Periodic{jobs: jobs, resumes: tips, now: func() time.Time { return now }}
	p.Tick(context.Background())
	p.Tick(context.Background())
	assert.Equal(t, 2, tips.calls, "a failure is logged and asked again at the next tick")
	now = time.Date(2026, 11, 24, 22, 0, 0, 0, time.UTC)
	p.Tick(context.Background())
	assert.Equal(t, 2, tips.calls)
}

type fakeResumeAPI struct {
	calls int
	err   error
}

func (f *fakeResumeAPI) SendTips(context.Context) error { f.calls++; return f.err }

type fakeNotificationAPI struct {
	calls int
	err   error
}

func (f *fakeNotificationAPI) SendActivationNudges(context.Context) (notification.ActivationNudges, error) {
	f.calls++
	return notification.ActivationNudges{NoCV: 1}, f.err
}

func TestPeriodicActivationNudgesAreAskedHourlyNotEveryTick(t *testing.T) {
	now := time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC)
	nudges := &fakeNotificationAPI{err: errors.New("notification-api down")}
	p := &Periodic{jobs: &fakeJobAPI{}, notifications: nudges, now: func() time.Time { return now }}
	for i := 0; i < 5; i++ { // five ticks of 30 s
		p.Tick(context.Background())
		now = now.Add(30 * time.Second)
	}
	assert.Equal(t, 1, nudges.calls, "one call for the ticks of the hour, even when it fails")

	now = now.Add(nudgesEvery)
	p.Tick(context.Background())
	assert.Equal(t, 2, nudges.calls, "asked again an hour after the last call")
}

func TestPeriodicActivationNudgesOnlyInTunisDaytime(t *testing.T) {
	now := time.Date(2026, 11, 24, 6, 59, 0, 0, time.UTC) // 07:59 in Tunis
	nudges := &fakeNotificationAPI{}
	p := &Periodic{jobs: &fakeJobAPI{}, notifications: nudges, now: func() time.Time { return now }}
	p.Tick(context.Background())
	assert.Equal(t, 0, nudges.calls, "before 08:00 in Tunis")

	now = time.Date(2026, 11, 24, 7, 0, 0, 0, time.UTC) // 08:00
	p.Tick(context.Background())
	assert.Equal(t, 1, nudges.calls)

	nudges.err = errors.New("notification-api down")
	now = time.Date(2026, 11, 24, 18, 59, 0, 0, time.UTC) // 19:59, 11 h later
	p.Tick(context.Background())
	assert.Equal(t, 2, nudges.calls, "a failure is logged and asked again at the next tick")

	now = time.Date(2026, 11, 24, 19, 0, 0, 0, time.UTC) // 20:00
	p.Tick(context.Background())
	assert.Equal(t, 2, nudges.calls, "not in the evening or at night")

	(&Periodic{jobs: &fakeJobAPI{}, now: func() time.Time { return time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC) }}).Tick(context.Background())
	assert.Equal(t, 2, nudges.calls, "without a notification client nothing is asked")
}

func TestPeriodicLogoFill(t *testing.T) {
	// 01:00 UTC is night in Tunis: logos are filled day and night.
	now := time.Date(2026, 11, 24, 1, 0, 0, 0, time.UTC)
	jobs := &fakeJobAPI{}
	p := &Periodic{jobs: jobs, now: func() time.Time { return now }}
	p.Tick(context.Background())
	p.Tick(context.Background())
	assert.Equal(t, 1, jobs.logos, "once an hour")
	assert.Equal(t, 20, jobs.logoLimit)

	now = now.Add(time.Hour)
	jobs.logosErr = errors.New("job-api down")
	p.Tick(context.Background())
	p.Tick(context.Background())
	assert.Equal(t, 3, jobs.logos, "a failed fill is tried again next tick")
}

func TestPeriodicBooksAutoPublish(t *testing.T) {
	// 01:00 UTC is night in Tunis: books are published day and night.
	now := time.Date(2026, 11, 24, 1, 0, 0, 0, time.UTC)
	jobs := &fakeJobAPI{}
	p := &Periodic{jobs: jobs, now: func() time.Time { return now }}
	p.Tick(context.Background())
	p.Tick(context.Background())
	assert.Equal(t, 1, jobs.books, "once an hour")

	now = now.Add(time.Hour)
	jobs.booksErr = errors.New("job-api down")
	p.Tick(context.Background())
	p.Tick(context.Background())
	assert.Equal(t, 3, jobs.books, "a failed auto-publish is tried again next tick")
}
