package store

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"

	"github.com/Gallantly5399/runmesh/internal/domain"
)

type record struct {
	run     domain.Run
	spec    domain.Spec
	specRaw string
}

// MemoryStore is a thread-safe in-memory run store with idempotent creation
// and RowVersion-based optimistic locking (CAS).
type MemoryStore struct {
	mu           sync.RWMutex
	order        []string
	byID         map[string]record
	byRequestKey map[string]string
}

// NewMemoryStore initializes an empty in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		byID:         make(map[string]record),
		byRequestKey: make(map[string]string),
	}
}

// CreateRun stores a new run idempotently by spec.RequestKey.
// Repeating the exact same spec returns the original run ID; reusing the key
// with a different spec returns domain.ErrRequestKeyConflict.
func (s *MemoryStore) CreateRun(_ context.Context, spec domain.Spec, run domain.Run) (string, error) {
	raw, err := json.Marshal(spec)
	if err != nil {
		return "", fmt.Errorf("encode spec: %w", err)
	}
	specRaw := string(raw)

	s.mu.Lock()
	defer s.mu.Unlock()

	if existingID, ok := s.byRequestKey[spec.RequestKey]; ok {
		existing := s.byID[existingID]
		if existing.specRaw != specRaw {
			return "", domain.ErrRequestKeyConflict
		}
		return existingID, nil
	}

	cloned := cloneRun(run)
	s.order = append(s.order, cloned.ID)
	s.byID[cloned.ID] = record{run: cloned, spec: spec, specRaw: specRaw}
	s.byRequestKey[spec.RequestKey] = cloned.ID
	return cloned.ID, nil
}

// GetRun returns a deep copy of the run and its immutable submission spec.
func (s *MemoryStore) GetRun(_ context.Context, id string) (domain.Run, domain.Spec, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rec, ok := s.byID[id]
	if !ok {
		return domain.Run{}, domain.Spec{}, domain.ErrNotFound
	}
	return cloneRun(rec.run), rec.spec, nil
}

// ListRuns returns at most limit runs ordered newest-first.
func (s *MemoryStore) ListRuns(_ context.Context, limit int) ([]domain.Run, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]domain.Run, 0)
	for _, v := range slices.Backward(s.order) {
		if len(out) >= limit {
			break
		}
		out = append(out, cloneRun(s.byID[v].run))
	}
	return out, nil
}

// ListQueued returns all queued runs ordered oldest-first (FIFO).
func (s *MemoryStore) ListQueued(_ context.Context) ([]domain.Run, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]domain.Run, 0)
	for _, id := range s.order {
		if s.byID[id].run.State == domain.StateQueued {
			out = append(out, cloneRun(s.byID[id].run))
		}
	}
	return out, nil
}

// UpdateRunCAS replaces a stored run only when its RowVersion matches the stored value.
// On success, RowVersion is incremented and the saved copy is returned.
func (s *MemoryStore) UpdateRunCAS(_ context.Context, run domain.Run) (domain.Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rec, ok := s.byID[run.ID]
	if !ok {
		return domain.Run{}, domain.ErrNotFound
	}
	if rec.run.RowVersion != run.RowVersion {
		return domain.Run{}, domain.ErrOptimisticLock
	}

	next := cloneRun(run)
	next.RowVersion++
	rec.run = next
	s.byID[run.ID] = rec
	return cloneRun(next), nil
}

func cloneRun(r domain.Run) domain.Run {
	r.Events = slices.Clone(r.Events)
	r.Logs = slices.Clone(r.Logs)
	if r.Events == nil {
		r.Events = []domain.Event{}
	}
	if r.Logs == nil {
		r.Logs = []string{}
	}
	return r
}
