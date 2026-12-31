package store_test

import (
	"testing"

	"github.com/Gallantly5399/runmesh/internal/domain"
	"github.com/Gallantly5399/runmesh/internal/store"
)

func TestMemoryStoreContract(t *testing.T) {
	t.Run("create and get", func(t *testing.T) {
		testCreateAndGet(t, func(*testing.T) createGetStore { return store.NewMemoryStore() })
	})
	t.Run("queue", func(t *testing.T) {
		testQueue(t, func(*testing.T) queueStore { return store.NewMemoryStore() })
	})
	t.Run("list runs", func(t *testing.T) {
		testListRuns(t, func(*testing.T) listStore { return store.NewMemoryStore() })
	})
}

func TestMemoryStoreReturnsCopies(t *testing.T) {
	st := store.NewMemoryStore()
	run := mustCreate(t, st, "id-1")
	run.AddEvent(contractTime, "accepted")
	if _, err := st.UpdateRunCAS(testContext(t), run); err != nil {
		t.Fatalf("UpdateRunCAS() error = %v", err)
	}

	queued, err := st.ListQueued(testContext(t))
	if err != nil {
		t.Fatalf("ListQueued() error = %v", err)
	}
	requireIDs(t, "ListQueued()", queued, "id-1")
	queued[0].Events[0] = domain.Event{Message: "changed by caller"}

	if got, _ := mustGet(t, st, "id-1"); got.Events[0].Message != "accepted" {
		t.Fatalf("stored event = %q, want callers to receive a copy", got.Events[0].Message)
	}
}
