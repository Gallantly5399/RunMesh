package scheduler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"github.com/Gallantly5399/runmesh/internal/domain"
	"github.com/Gallantly5399/runmesh/internal/executor"
)

// RunStore is the minimal persistence contract required by the scheduler.
type RunStore interface {
	CreateRun(ctx context.Context, spec domain.Spec, run domain.Run) (string, error)
	GetRun(ctx context.Context, id string) (domain.Run, domain.Spec, error)
	ListRuns(ctx context.Context) ([]domain.Run, error)
	UpdateRunCAS(ctx context.Context, run domain.Run) (domain.Run, error)
}

// Scheduler validates submissions, persists queued runs, and dispatches them to a Runner.
type Scheduler struct {
	store  RunStore
	runner executor.Runner
	wake   chan struct{}
	now    func() time.Time
}

// New builds a Scheduler wired to a RunStore and an execution Runner.
func New(store RunStore, runner executor.Runner) *Scheduler {
	return &Scheduler{
		store:  store,
		runner: runner,
		wake:   make(chan struct{}, 1),
		now:    func() time.Time { return time.Now().UTC() },
	}
}

// Submit validates spec, creates a queued run idempotently, and wakes the dispatch loop.
func (s *Scheduler) Submit(ctx context.Context, spec domain.Spec) (string, error) {
	if err := spec.Validate(); err != nil {
		return "", err
	}
	id, err := newRunID()
	if err != nil {
		return "", fmt.Errorf("generate run id: %w", err)
	}

	now := s.now()
	run := domain.NewQueuedRun(id, spec, now)
	run.AddEvent(now, "accepted into scheduling queue")

	savedID, err := s.store.CreateRun(ctx, spec, run)
	if err != nil {
		return "", err
	}
	s.notify()
	return savedID, nil
}

// Start runs the background dispatch loop until ctx is cancelled.
func (s *Scheduler) Start(ctx context.Context) {
	s.drain(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.wake:
			s.drain(ctx)
		}
	}
}

func (s *Scheduler) notify() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Scheduler) drain(ctx context.Context) {
	runs, err := s.store.ListRuns(ctx)
	if err != nil {
		log.Printf("scheduler: list runs failed: %v", err)
		return
	}
	// ListRuns returns newest-first; iterate backwards to dispatch FIFO.
	for i := len(runs) - 1; i >= 0; i-- {
		if ctx.Err() != nil {
			return
		}
		if runs[i].State == domain.StateQueued {
			s.dispatchOne(ctx, runs[i].ID)
		}
	}
}

func (s *Scheduler) dispatchOne(ctx context.Context, id string) {
	run, spec, err := s.store.GetRun(ctx, id)
	if err != nil || run.State != domain.StateQueued {
		return
	}

	now := s.now()
	run.Platform = s.runner.Platform()
	run.State = domain.StateRunning
	run.UpdatedAt = now
	run.AddEvent(now, fmt.Sprintf("dispatched to %s", run.Platform))

	run, err = s.store.UpdateRunCAS(ctx, run)
	if err != nil {
		log.Printf("scheduler: claim run %s failed: %v", id, err)
		return
	}

	out, runErr := s.runner.Run(ctx, run, spec)
	for _, line := range out.Logs {
		run.AppendLog(line)
	}

	doneAt := s.now()
	run.UpdatedAt = doneAt
	if runErr != nil {
		run.State = domain.StateFailed
		run.Result = domain.ResultUnavailable
		run.AddEvent(doneAt, fmt.Sprintf("execution failed: %v", runErr))
	} else {
		run.State = domain.StateSucceeded
		run.Result = domain.ResultReady
		run.AddEvent(doneAt, "execution succeeded")
	}

	if _, err := s.store.UpdateRunCAS(context.WithoutCancel(ctx), run); err != nil {
		log.Printf("scheduler: finalize run %s failed: %v", id, err)
	}
}

func newRunID() (string, error) {
	var b [10]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
