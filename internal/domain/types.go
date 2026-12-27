package domain

import (
	"strings"
	"time"
)

// Platform identifies a compute backend managed by RunMesh.
type Platform string

const (
	PlatformAuto   Platform = "auto"
	PlatformKaggle Platform = "kaggle"
	PlatformJasper Platform = "jasper"
	PlatformLocal  Platform = "local"
	PlatformColab  Platform = "colab"
)

// IsConcrete reports whether p names one of the registered execution backends.
func (p Platform) IsConcrete() bool {
	switch p {
	case PlatformKaggle, PlatformJasper, PlatformLocal, PlatformColab:
		return true
	default:
		return false
	}
}

// DisplayName returns the human-readable label for a platform.
func (p Platform) DisplayName() string {
	switch p {
	case PlatformAuto:
		return "Auto"
	case PlatformKaggle:
		return "Kaggle"
	case PlatformJasper:
		return "Jasper (havok)"
	case PlatformLocal:
		return "Local"
	case PlatformColab:
		return "Google Colab"
	default:
		return string(p)
	}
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

// ConnectionState describes the current health of an execution backend.
type ConnectionState string

const (
	ConnAvailable ConnectionState = "available"
	ConnOffline   ConnectionState = "offline"
	ConnPaused    ConnectionState = "paused"
	ConnUnknown   ConnectionState = "unknown"
)

// MinSlurmPollMinutes is the minimum allowed status polling interval for Slurm jobs.
const MinSlurmPollMinutes = 2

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

// Validate checks pure domain constraints on a submission Spec without performing any I/O.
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
	if s.Platform != "" && s.Platform != PlatformAuto {
		if !s.Platform.IsConcrete() {
			return Invalidf("unknown platform %q", s.Platform)
		}
		if !s.Timing {
			return Invalidf("only trusted timing runs may pin a specific platform")
		}
	}
	for _, p := range s.Options.Platforms {
		if !p.IsConcrete() {
			return Invalidf("unknown platform %q in options.platforms", p)
		}
	}
	if s.Options.Accelerator != "" {
		return Invalidf("accelerator is assigned automatically by the scheduler")
	}
	if s.Options.PollMinutes != 0 && s.Options.PollMinutes < MinSlurmPollMinutes {
		return Invalidf("pollMinutes must be at least %d", MinSlurmPollMinutes)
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

// Connection describes the live status of a compute backend for the console API.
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
