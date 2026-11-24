package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type fakeJobAPI struct {
	due, cleanups int
	dueErr        error
	cleanErr      error
}

func (f *fakeJobAPI) RunDueSources(context.Context) error  { f.due++; return f.dueErr }
func (f *fakeJobAPI) CleanupExpired(context.Context) error { f.cleanups++; return f.cleanErr }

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
	go func() { NewPeriodic(jobs).Run(ctx, time.Hour); close(done) }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run must stop when its context is cancelled")
	}
	assert.Equal(t, 1, jobs.due, "the first tick is immediate")
}
