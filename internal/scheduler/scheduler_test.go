package scheduler_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Gallantly5399/runmesh/internal/domain"
	"github.com/Gallantly5399/runmesh/internal/executor"
	"github.com/Gallantly5399/runmesh/internal/scheduler"
	"github.com/Gallantly5399/runmesh/internal/store"
)

type fakeRunner struct {
	platform domain.Platform
	fn       func(ctx context.Context, run domain.Run, spec domain.Spec) (executor.Output, error)
}

func (f fakeRunner) Platform() domain.Platform { return f.platform }
func (f fakeRunner) Run(ctx context.Context, run domain.Run, spec domain.Spec) (executor.Output, error) {
	return f.fn(ctx, run, spec)
}

func TestSchedulerDispatchesSuccessAndFailure(t *testing.T) {
	tests := []struct {
		name       string
		runErr     error
		wantState  domain.RunState
		wantResult domain.ResultState
	}{
		{"succeeds", nil, domain.StateSucceeded, domain.ResultReady},
		{"fails", errors.New("boom"), domain.StateFailed, domain.ResultUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := store.NewMemoryStore()
			done := make(chan struct{})
			runner := fakeRunner{
				platform: "local",
				fn: func(ctx context.Context, run domain.Run, spec domain.Spec) (executor.Output, error) {
					defer close(done)
					return executor.Output{Logs: []string{"step ok"}}, tt.runErr
				},
			}

			sched := scheduler.New(st, runner)
			ctx, cancel := context.WithCancel(context.Background())
			loopDone := make(chan struct{})
			go func() {
				defer close(loopDone)
				sched.Start(ctx)
			}()

			id, err := sched.Submit(ctx, domain.Spec{
				RequestKey: "req-" + tt.name,
				Experiment: "EXP-1",
				Title:      "Test",
				Resource:   domain.ResourceCPU,
				SourceDir:  "/tmp",
			})
			if err != nil {
				t.Fatalf("Submit() error = %v", err)
			}

			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("timed out waiting for runner")
			}

			// Wait briefly for scheduler to persist final state.
			var got domain.Run
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				got, _, err = st.GetRun(ctx, id)
				if err == nil && got.IsTerminal() {
					break
				}
				time.Sleep(5 * time.Millisecond)
			}

			cancel()
			<-loopDone

			if got.State != tt.wantState || got.Result != tt.wantResult {
				t.Fatalf("final run = (state=%s result=%s), want (%s, %s)", got.State, got.Result, tt.wantState, tt.wantResult)
			}
			if got.Platform != "local" {
				t.Errorf("Platform = %q, want local", got.Platform)
			}
			if len(got.Logs) != 1 || got.Logs[0] != "step ok" {
				t.Errorf("Logs = %q, want [step ok]", got.Logs)
			}
		})
	}
}

func TestSchedulerDispatchesQueuedRunsOldestFirst(t *testing.T) {
	st := store.NewMemoryStore()
	want := []string{"id-1", "id-2", "id-3"}
	for _, id := range want {
		spec := domain.Spec{RequestKey: "req-" + id, Experiment: "EXP-1", Title: "Test", Resource: domain.ResourceCPU}
		if _, err := st.CreateRun(context.Background(), spec, domain.NewQueuedRun(id, spec, time.Now())); err != nil {
			t.Fatalf("CreateRun(%s) error = %v", id, err)
		}
	}

	dispatched := make(chan string, len(want))
	sched := scheduler.New(st, fakeRunner{
		platform: "local",
		fn: func(_ context.Context, run domain.Run, _ domain.Spec) (executor.Output, error) {
			dispatched <- run.ID
			return executor.Output{}, nil
		},
	})
	ctx, cancel := context.WithCancel(context.Background())
	loopDone := make(chan struct{})
	go func() {
		defer close(loopDone)
		sched.Start(ctx)
	}()
	defer func() {
		cancel()
		<-loopDone
	}()

	var got []string
	for range want {
		select {
		case id := <-dispatched:
			got = append(got, id)
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out after dispatching %v, want %v", got, want)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("dispatch order = %v, want %v", got, want)
	}
}
