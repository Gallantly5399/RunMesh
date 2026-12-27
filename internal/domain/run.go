package domain

import "time"

const (
	MaxEvents = 150
	MaxLogs   = 50
)

// Run is the core aggregate tracking one experiment execution and its result state.
// All methods use pointer receivers consistently.
type Run struct {
	ID         string      `json:"id"`
	Experiment string      `json:"experiment"`
	Title      string      `json:"title"`
	ResearchID string      `json:"researchId"`
	Platform   Platform    `json:"platform"`
	Resource   Resource    `json:"resource,omitempty"`
	Timing     bool        `json:"timing,omitempty"`
	State      RunState    `json:"state"`
	Result     ResultState `json:"result"`
	Events     []Event     `json:"events"`
	Logs       []string    `json:"logs"`

	// Optimistic concurrency version and audit timestamps managed by the store.
	RowVersion int64     `json:"-"`
	CreatedAt  time.Time `json:"-"`
	UpdatedAt  time.Time `json:"-"`
}

// NewQueuedRun creates a freshly accepted Run in the queued/pending state
// with initialized non-nil slices for clean JSON serialization.
func NewQueuedRun(id string, spec Spec, now time.Time) Run {
	ts := now.UTC()
	return Run{
		ID:         id,
		Experiment: spec.Experiment,
		Title:      spec.Title,
		ResearchID: spec.ResearchID,
		Platform:   PlatformAuto,
		Resource:   spec.Resource,
		Timing:     spec.Timing,
		State:      StateQueued,
		Result:     ResultPending,
		Events:     []Event{},
		Logs:       []string{},
		RowVersion: 1,
		CreatedAt:  ts,
		UpdatedAt:  ts,
	}
}

// IsTerminal reports whether remote execution has reached a final state.
func (r *Run) IsTerminal() bool {
	switch r.State {
	case StateSucceeded, StateFailed, StateCancelled, StateUnknown:
		return true
	default:
		return false
	}
}

// AddEvent appends a lifecycle event at the given timestamp, capping history at MaxEvents.
func (r *Run) AddEvent(at time.Time, msg string) {
	r.Events = append(r.Events, Event{At: at.UTC(), Message: msg})
	if len(r.Events) > MaxEvents {
		r.Events = r.Events[len(r.Events)-MaxEvents:]
	}
}

// AppendLog adds a status log line and retains at most MaxLogs trailing entries.
func (r *Run) AppendLog(msg string) {
	if msg == "" {
		return
	}
	r.Logs = append(r.Logs, msg)
	if len(r.Logs) > MaxLogs {
		r.Logs = r.Logs[len(r.Logs)-MaxLogs:]
	}
}
