package executor

import (
	"context"

	"github.com/Gallantly5399/runmesh/internal/domain"
)

// Output captures the log lines produced by one execution attempt.
type Output struct {
	Logs []string
}

// Runner executes a single run on a concrete compute backend.
type Runner interface {
	Platform() domain.Platform
	Run(ctx context.Context, run domain.Run, spec domain.Spec) (Output, error)
}
