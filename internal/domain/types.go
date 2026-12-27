package domain

import (
	"strings"
	"time"
)

// Platform identifies a compute machine registered with RunMesh (e.g. "local",
// "havok", "lab-node-2"). Concrete machine names are supplied at runtime via
// configuration or backend registration rather than hardcoded in domain.
type Platform string

// PlatformAuto is the sole engine-level sentinel meaning "let the scheduler pick".
const PlatformAuto Platform = "auto"

// MaxPlatformIDLen caps concrete machine identifier length.
const MaxPlatformIDLen = 64

// IsAuto reports whether p leaves target selection to the scheduler.
func (p Platform) IsAuto() bool {
	return p == "" || p == PlatformAuto
}

// IsValidTarget reports whether p is a syntactically valid concrete machine ID:
// 1–64 chars, starting with [a-z0-9], containing only [a-z0-9_-], and not "auto".
func (p Platform) IsValidTarget() bool {
	if p == "" || p == PlatformAuto || len(p) > MaxPlatformIDLen {
		return false
	}
	for i := 0; i < len(p); i++ {
		c := p[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
		if i == 0 && !isAlphaNum {
			return false
		}
		if !isAlphaNum && c != '-' && c != '_' {
			return false
		}
	}
	return true
}

// BackendKind identifies an executor driver family (for example "local", "slurm",
// "kaggle", or "colab"). Multiple registered machines may share one BackendKind.
type BackendKind string

// Capabilities declares behavioral traits of a registered machine so lifecycle
// and scheduling rules depend on capabilities instead of hardcoded platform names.
type Capabilities struct {
	ExclusiveTiming       bool // Trusted timing runs require exclusive access to the machine.
	FreeSlotOnCollect     bool // Compute slot is freed once remote execution ends (during result collection).
	AsyncRemoteCancel     bool // Active remote runs accept asynchronous cancel requests.
	RetryCollectOnUnknown bool // Runs in StateUnknown may still retry artifact collection.
	AllowCloseUnconfirmed bool // Unconfirmed runs may be closed manually by user cancellation.
	SupportsDrive         bool // Supports mounting external cloud drive storage.
	SupportsExternalFiles bool // Supports pre-fetching external dataset files before execution.
}

// Resource identifies the compute hardware class requested by a run.
type Resource string

const (
	ResourceCPU Resource = "cpu"
	ResourceGPU Resource = "gpu"
)

// RunState represents the remote execution lifecycle of a run.
type RunState string

const (
	StateQueued       RunState = "queued"
	StateSubmitting   RunState = "submitting"
	StateRemoteQueued RunState = "remote_queued"
	StateUnconfirmed  RunState = "unconfirmed"
	StateRunning      RunState = "running"
	StateSucceeded    RunState = "succeeded"
	StateFailed       RunState = "failed"
	StateCancelled    RunState = "cancelled"
	StateUnknown      RunState = "unknown"
)

// Stage identifies sub-phases while a run is in StateSubmitting before the user entry starts.
type Stage string

const (
	StageNone       Stage = ""
	StageAllocating Stage = "allocating"
	StagePreparing  Stage = "preparing"
	StageStarting   Stage = "starting"
)

// ResultState tracks local artifact collection independently from execution state.
type ResultState string

const (
	ResultPending     ResultState = "pending"
	ResultCollecting  ResultState = "collecting"
	ResultReady       ResultState = "ready"
	ResultUnavailable ResultState = "unavailable"
	ResultFailed      ResultState = "failed"
)

// ConnectionState describes the current health of a registered machine.
type ConnectionState string

const (
	ConnAvailable ConnectionState = "available"
	ConnOffline   ConnectionState = "offline"
	ConnPaused    ConnectionState = "paused"
	ConnUnknown   ConnectionState = "unknown"
)

// MinPollMinutes is the minimum allowed status polling interval for polled remote backends.
const MinPollMinutes = 2

// Options holds optional, backend-specific submission settings.
type Options struct {
	Script      string     `json:"script,omitempty"`
	ResultPaths string     `json:"resultPaths,omitempty"`
	Notebook    string     `json:"notebook,omitempty"`
	Entry       string     `json:"entry,omitempty"`
	Accelerator string     `json:"accelerator,omitempty"`
	Drive       bool       `json:"drive,omitempty"`
	KaggleFiles []string   `json:"kaggleFiles,omitempty"`
	Platforms   []Platform `json:"platforms,omitempty"`
	PollMinutes int        `json:"pollMinutes,omitempty"`
}

// Spec is the immutable user submission request used for idempotency and auditing.
type Spec struct {
	RequestKey string   `json:"requestKey"`
	InputID    string   `json:"inputId,omitempty"`
	Experiment string   `json:"experiment"`
	Title      string   `json:"title"`
	ResearchID string   `json:"researchId"`
	Platform   Platform `json:"platform"`
	Resource   Resource `json:"resource,omitempty"`
	Timing     bool     `json:"timing,omitempty"`
	SourceDir  string   `json:"sourceDir"`
	ResultDir  string   `json:"resultDir"`
	Options    Options  `json:"options"`
}

// Validate checks stateless submission invariants without consulting disk, database,
// or the runtime machine catalog. Fleet membership and capability compatibility are
// checked separately against the active Catalog.
func (s Spec) Validate() error {
	if len(s.RequestKey) < 1 || len(s.RequestKey) > 180 {
		return Invalidf("requestKey must be between 1 and 180 characters")
	}
	if strings.TrimSpace(s.Experiment) == "" || strings.TrimSpace(s.Title) == "" {
		return Invalidf("experiment and title are required")
	}
	if s.Resource != ResourceCPU && s.Resource != ResourceGPU {
		return Invalidf("resource must be cpu or gpu")
	}
	if !s.Platform.IsAuto() {
		if !s.Platform.IsValidTarget() {
			return Invalidf("invalid platform identifier %q", s.Platform)
		}
		if !s.Timing {
			return Invalidf("only trusted timing runs may pin a specific platform")
		}
	}
	for _, p := range s.Options.Platforms {
		if !p.IsValidTarget() {
			return Invalidf("invalid platform identifier %q in options.platforms", p)
		}
	}
	if s.Options.Accelerator != "" {
		return Invalidf("accelerator is assigned automatically by the scheduler")
	}
	if s.Options.PollMinutes != 0 && s.Options.PollMinutes < MinPollMinutes {
		return Invalidf("pollMinutes must be at least %d", MinPollMinutes)
	}
	return nil
}

// Event records a timeline transition or coalesced routine attempt on a run.
type Event struct {
	At      time.Time  `json:"at"`
	Message string     `json:"message"`
	Key     string     `json:"key,omitempty"`
	Count   int        `json:"count,omitempty"`
	First   *time.Time `json:"firstAt,omitempty"`
}

// Artifact represents a verified output file collected from a compute backend.
type Artifact struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
	Hash string `json:"sha256"`
}

// Connection describes the live status of a compute machine for the console API.
type Connection struct {
	Platform       Platform        `json:"platform"`
	State          ConnectionState `json:"state"`
	Detail         string          `json:"detail"`
	ConfirmedAt    *time.Time      `json:"confirmedAt"`
	NextCheckAt    *time.Time      `json:"nextCheckAt,omitempty"`
	Limit          string          `json:"limit,omitempty"`
	Disabled       bool            `json:"disabled,omitempty"`
	DisabledReason string          `json:"disabledReason,omitempty"`
	RetryDue       bool            `json:"-"`
}

// Project groups runs under an optional research note or project identifier.
type Project struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	NoteURI string `json:"noteUri,omitempty"`
}
