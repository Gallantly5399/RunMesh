package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Gallantly5399/runmesh/internal/domain"
	"github.com/Gallantly5399/runmesh/internal/store"
)

func TestMemoryStoreIdempotencyAndCAS(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 28, 2, 0, 0, 0, time.UTC)
	st := store.NewMemoryStore()

	spec := domain.Spec{
		RequestKey: "req-1",
		Experiment: "EXP-1",
		Title:      "First run",
		Resource:   domain.ResourceCPU,
		SourceDir:  "/tmp/src",
	}
	run := domain.NewQueuedRun("id-1", spec, now)

	id, err := st.CreateRun(ctx, spec, run)
	if err != nil || id != "id-1" {
		t.Fatalf("CreateRun() = (%q, %v), want (id-1, nil)", id, err)
	}

	// Repeating the exact same RequestKey + Spec returns the original ID.
	dupID, err := st.CreateRun(ctx, spec, domain.NewQueuedRun("id-2", spec, now))
	if err != nil || dupID != "id-1" {
		t.Fatalf("idempotent retry = (%q, %v), want (id-1, nil)", dupID, err)
	}

	// Reusing RequestKey with a changed Spec fails with ErrRequestKeyConflict.
	changed := spec
	changed.Title = "Different title"
	if _, err := st.CreateRun(ctx, changed, domain.NewQueuedRun("id-3", changed, now)); !errors.Is(err, domain.ErrRequestKeyConflict) {
		t.Fatalf("conflicting RequestKey error = %v, want ErrRequestKeyConflict", err)
	}

	// Optimistic lock CAS succeeds once and rejects stale RowVersion.
	loaded, _, err := st.GetRun(ctx, "id-1")
	if err != nil {
		t.Fatalf("GetRun() error = %v", err)
	}
	stale := loaded

	loaded.State = domain.StateRunning
	updated, err := st.UpdateRunCAS(ctx, loaded)
	if err != nil {
		t.Fatalf("UpdateRunCAS() error = %v", err)
	}
	if updated.RowVersion != 2 {
		t.Errorf("RowVersion = %d, want 2", updated.RowVersion)
	}

	stale.State = domain.StateCancelled
	if _, err := st.UpdateRunCAS(ctx, stale); !errors.Is(err, domain.ErrOptimisticLock) {
		t.Fatalf("stale CAS error = %v, want ErrOptimisticLock", err)
	}

	// Missing run returns ErrNotFound.
	if _, _, err := st.GetRun(ctx, "does-not-exist"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing GetRun error = %v, want ErrNotFound", err)
	}
}
