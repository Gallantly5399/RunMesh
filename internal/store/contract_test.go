package store_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/Gallantly5399/runmesh/internal/domain"
)

// The contract tests describe behavior that every run store must share.
// Each group needs only the methods in its interface, so a new store can
// adopt the groups one at a time.

// createGetStore is the part of a run store that saves and loads single runs.
type createGetStore interface {
	CreateRun(ctx context.Context, spec domain.Spec, run domain.Run) (string, error)
	GetRun(ctx context.Context, id string) (domain.Run, domain.Spec, error)
}

// queueStore adds the methods that the scheduler needs to dispatch runs.
type queueStore interface {
	createGetStore
	ListQueued(ctx context.Context) ([]domain.Run, error)
	UpdateRunCAS(ctx context.Context, run domain.Run) (domain.Run, error)
}

// listStore adds the listing used by the HTTP API.
type listStore interface {
	createGetStore
	ListRuns(ctx context.Context, limit int) ([]domain.Run, error)
}

// contractTime has whole microseconds, the finest precision PostgreSQL stores.
var contractTime = time.Date(2026, 12, 30, 2, 0, 0, 123456000, time.UTC)

func contractSpec(requestKey string) domain.Spec {
	return domain.Spec{
		RequestKey: requestKey,
		Experiment: "EXP-1",
		Title:      "Contract run",
		ResearchID: "research-1",
		Platform:   domain.PlatformAuto,
		Resource:   domain.ResourceCPU,
		SourceDir:  "/tmp/src",
		ResultDir:  "/tmp/out",
		Options:    domain.Options{Entry: "task.py", KaggleFiles: []string{"a.csv", "b.csv"}},
	}
}

// mustCreate stores a queued run whose request key is derived from id.
func mustCreate(t *testing.T, st createGetStore, id string) domain.Run {
	t.Helper()
	spec := contractSpec("req-" + id)
	run := domain.NewQueuedRun(id, spec, contractTime)
	got, err := st.CreateRun(testContext(t), spec, run)
	if err != nil || got != id {
		t.Fatalf("CreateRun(%s) = (%q, %v), want (%s, nil)", id, got, err, id)
	}
	return run
}

func mustGet(t *testing.T, st createGetStore, id string) (domain.Run, domain.Spec) {
	t.Helper()
	run, spec, err := st.GetRun(testContext(t), id)
	if err != nil {
		t.Fatalf("GetRun(%s) error = %v", id, err)
	}
	return run, spec
}

// requireSameRun compares runs while ignoring the time zone used to express a timestamp.
func requireSameRun(t *testing.T, got, want domain.Run) {
	t.Helper()
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, want.CreatedAt)
	}
	if !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", got.UpdatedAt, want.UpdatedAt)
	}
	if got.RowVersion != want.RowVersion {
		t.Errorf("RowVersion = %d, want %d", got.RowVersion, want.RowVersion)
	}
	// The remaining fields are all part of the JSON representation.
	gotJSON, wantJSON := mustJSON(t, got), mustJSON(t, want)
	if gotJSON != wantJSON {
		t.Errorf("run mismatch\n got: %s\nwant: %s", gotJSON, wantJSON)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("encode %T: %v", v, err)
	}
	return string(raw)
}

func runIDs(runs []domain.Run) []string {
	ids := make([]string, 0, len(runs))
	for _, run := range runs {
		ids = append(ids, run.ID)
	}
	return ids
}

func requireIDs(t *testing.T, method string, runs []domain.Run, want ...string) {
	t.Helper()
	if got := runIDs(runs); !reflect.DeepEqual(got, want) {
		t.Fatalf("%s IDs = %v, want %v", method, got, want)
	}
}

func testCreateAndGet(t *testing.T, newStore func(t *testing.T) createGetStore) {
	t.Run("round trip keeps every field", func(t *testing.T) {
		st := newStore(t)
		spec := contractSpec("req-1")
		run := domain.NewQueuedRun("id-1", spec, contractTime)
		run.Timing = true
		run.AddEvent(contractTime, "accepted")
		run.AppendLog("first line")

		if id, err := st.CreateRun(testContext(t), spec, run); err != nil || id != "id-1" {
			t.Fatalf("CreateRun() = (%q, %v), want (id-1, nil)", id, err)
		}
		gotRun, gotSpec := mustGet(t, st, "id-1")
		requireSameRun(t, gotRun, run)
		if !reflect.DeepEqual(gotSpec, spec) {
			t.Errorf("spec = %+v, want %+v", gotSpec, spec)
		}
	})

	t.Run("nil events and logs come back empty", func(t *testing.T) {
		st := newStore(t)
		spec := contractSpec("req-1")
		run := domain.NewQueuedRun("id-1", spec, contractTime)
		run.Events, run.Logs = nil, nil

		if _, err := st.CreateRun(testContext(t), spec, run); err != nil {
			t.Fatalf("CreateRun() error = %v", err)
		}
		got, _ := mustGet(t, st, "id-1")
		if got.Events == nil || got.Logs == nil {
			t.Errorf("Events nil = %t, Logs nil = %t, want both non-nil", got.Events == nil, got.Logs == nil)
		}
	})

	t.Run("missing run", func(t *testing.T) {
		st := newStore(t)
		if _, _, err := st.GetRun(testContext(t), "missing"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("GetRun() error = %v, want ErrNotFound", err)
		}
	})

	t.Run("same request returns the original run", func(t *testing.T) {
		st := newStore(t)
		want := mustCreate(t, st, "id-1")
		spec := contractSpec("req-id-1")

		id, err := st.CreateRun(testContext(t), spec, domain.NewQueuedRun("id-2", spec, contractTime))
		if err != nil || id != "id-1" {
			t.Fatalf("repeated CreateRun() = (%q, %v), want (id-1, nil)", id, err)
		}
		got, _ := mustGet(t, st, "id-1")
		requireSameRun(t, got, want)
		if _, _, err := st.GetRun(testContext(t), "id-2"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("GetRun(id-2) error = %v, want ErrNotFound", err)
		}
	})

	t.Run("reused key with another spec conflicts", func(t *testing.T) {
		st := newStore(t)
		mustCreate(t, st, "id-1")
		changed := contractSpec("req-id-1")
		changed.Title = "Different title"

		_, err := st.CreateRun(testContext(t), changed, domain.NewQueuedRun("id-2", changed, contractTime))
		if !errors.Is(err, domain.ErrRequestKeyConflict) {
			t.Fatalf("CreateRun() error = %v, want ErrRequestKeyConflict", err)
		}
	})

	t.Run("concurrent identical requests create one run", func(t *testing.T) {
		st := newStore(t)
		ctx := testContext(t)
		spec := contractSpec("req-1")
		const workers = 8
		ids, errs := make([]string, workers), make([]error, workers)

		var wg sync.WaitGroup
		for i := range workers {
			wg.Go(func() {
				run := domain.NewQueuedRun(fmt.Sprintf("id-%d", i), spec, contractTime)
				ids[i], errs[i] = st.CreateRun(ctx, spec, run)
			})
		}
		wg.Wait()

		for i := range workers {
			if errs[i] != nil {
				t.Fatalf("CreateRun() by worker %d error = %v", i, errs[i])
			}
			if ids[i] != ids[0] {
				t.Fatalf("CreateRun() IDs = %v, want one shared ID", ids)
			}
		}
	})
}

func testQueue(t *testing.T, newStore func(t *testing.T) queueStore) {
	t.Run("lists only queued runs oldest first", func(t *testing.T) {
		st := newStore(t)
		first := mustCreate(t, st, "id-1")
		second := mustCreate(t, st, "id-2")
		mustCreate(t, st, "id-3")

		// Updating the oldest run must not move it to the back of the queue.
		first.AddEvent(contractTime, "still waiting")
		if _, err := st.UpdateRunCAS(testContext(t), first); err != nil {
			t.Fatalf("UpdateRunCAS(id-1) error = %v", err)
		}
		second.State = domain.StateRunning
		if _, err := st.UpdateRunCAS(testContext(t), second); err != nil {
			t.Fatalf("UpdateRunCAS(id-2) error = %v", err)
		}

		queued, err := st.ListQueued(testContext(t))
		if err != nil {
			t.Fatalf("ListQueued() error = %v", err)
		}
		requireIDs(t, "ListQueued()", queued, "id-1", "id-3")
	})

	t.Run("empty queue", func(t *testing.T) {
		st := newStore(t)
		queued, err := st.ListQueued(testContext(t))
		if err != nil || len(queued) != 0 {
			t.Fatalf("ListQueued() = (%v, %v), want no runs", queued, err)
		}
	})

	t.Run("update saves the run and bumps its version", func(t *testing.T) {
		st := newStore(t)
		run := mustCreate(t, st, "id-1")
		run.Platform = "local"
		run.State = domain.StateSucceeded
		run.Result = domain.ResultReady
		run.UpdatedAt = contractTime.Add(time.Minute)
		run.AddEvent(run.UpdatedAt, "execution succeeded")
		run.AppendLog("done")

		updated, err := st.UpdateRunCAS(testContext(t), run)
		if err != nil {
			t.Fatalf("UpdateRunCAS() error = %v", err)
		}
		want := run
		want.RowVersion = 2
		requireSameRun(t, updated, want)
		stored, spec := mustGet(t, st, "id-1")
		requireSameRun(t, stored, want)
		if !reflect.DeepEqual(spec, contractSpec("req-id-1")) {
			t.Errorf("spec after update = %+v, want it unchanged", spec)
		}
	})

	t.Run("stale version is rejected", func(t *testing.T) {
		st := newStore(t)
		run := mustCreate(t, st, "id-1")
		if _, err := st.UpdateRunCAS(testContext(t), run); err != nil {
			t.Fatalf("first UpdateRunCAS() error = %v", err)
		}
		run.State = domain.StateCancelled
		if _, err := st.UpdateRunCAS(testContext(t), run); !errors.Is(err, domain.ErrOptimisticLock) {
			t.Fatalf("stale UpdateRunCAS() error = %v, want ErrOptimisticLock", err)
		}
		if got, _ := mustGet(t, st, "id-1"); got.State != domain.StateQueued {
			t.Errorf("State = %s, want the rejected update to change nothing", got.State)
		}
	})

	t.Run("updating a missing run", func(t *testing.T) {
		st := newStore(t)
		run := domain.NewQueuedRun("missing", contractSpec("req-1"), contractTime)
		if _, err := st.UpdateRunCAS(testContext(t), run); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("UpdateRunCAS() error = %v, want ErrNotFound", err)
		}
	})

	t.Run("concurrent updates have one winner", func(t *testing.T) {
		st := newStore(t)
		ctx := testContext(t)
		run := mustCreate(t, st, "id-1")
		const workers = 8
		errs := make([]error, workers)

		var wg sync.WaitGroup
		for i := range workers {
			wg.Go(func() {
				claimed := run
				claimed.State = domain.StateRunning
				_, errs[i] = st.UpdateRunCAS(ctx, claimed)
			})
		}
		wg.Wait()

		winners := 0
		for i, err := range errs {
			switch {
			case err == nil:
				winners++
			case !errors.Is(err, domain.ErrOptimisticLock):
				t.Errorf("UpdateRunCAS() by worker %d error = %v, want ErrOptimisticLock", i, err)
			}
		}
		if winners != 1 {
			t.Fatalf("winners = %d, want 1", winners)
		}
	})
}

func testListRuns(t *testing.T, newStore func(t *testing.T) listStore) {
	t.Run("newest first within the limit", func(t *testing.T) {
		st := newStore(t)
		for _, id := range []string{"id-1", "id-2", "id-3"} {
			mustCreate(t, st, id)
		}
		tests := []struct {
			limit int
			want  []string
		}{
			{limit: 0, want: []string{}},
			{limit: 1, want: []string{"id-3"}},
			{limit: 2, want: []string{"id-3", "id-2"}},
			{limit: 3, want: []string{"id-3", "id-2", "id-1"}},
			{limit: 10, want: []string{"id-3", "id-2", "id-1"}},
		}
		for _, tt := range tests {
			runs, err := st.ListRuns(testContext(t), tt.limit)
			if err != nil {
				t.Fatalf("ListRuns(%d) error = %v", tt.limit, err)
			}
			requireIDs(t, fmt.Sprintf("ListRuns(%d)", tt.limit), runs, tt.want...)
		}
	})

	t.Run("empty store returns a non-nil list", func(t *testing.T) {
		st := newStore(t)
		runs, err := st.ListRuns(testContext(t), 10)
		if err != nil {
			t.Fatalf("ListRuns() error = %v", err)
		}
		// A nil slice would reach the web console as null instead of [].
		if runs == nil || len(runs) != 0 {
			t.Fatalf("ListRuns() = %#v, want an empty non-nil slice", runs)
		}
	})
}
