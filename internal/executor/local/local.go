package local

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Gallantly5399/runmesh/internal/domain"
	"github.com/Gallantly5399/runmesh/internal/executor"
)

// Runner executes Python entry scripts directly on the local host for the minimal vertical slice.
type Runner struct {
	platform domain.Platform
	python   string
}

// New constructs a local Runner registered under the given machine platform ID.
func New(platform domain.Platform, python string) *Runner {
	if python == "" {
		python = "python3"
	}
	return &Runner{platform: platform, python: python}
}

// Platform returns the registered platform identifier of this runner.
func (r *Runner) Platform() domain.Platform {
	return r.platform
}

// Run executes spec.Options.Entry (defaulting to "task.py") inside spec.SourceDir.
func (r *Runner) Run(ctx context.Context, _ domain.Run, spec domain.Spec) (executor.Output, error) {
	if !filepath.IsAbs(spec.SourceDir) {
		return executor.Output{}, domain.Invalidf("sourceDir must be an absolute path")
	}
	entry := strings.TrimSpace(spec.Options.Entry)
	if entry == "" {
		entry = "task.py"
	}
	if !filepath.IsLocal(entry) {
		return executor.Output{}, domain.Invalidf("entry %q must stay within sourceDir", entry)
	}
	scriptPath := filepath.Join(spec.SourceDir, entry)
	if info, err := os.Stat(scriptPath); err != nil || info.IsDir() {
		return executor.Output{}, fmt.Errorf("entry script %q not found: %w", scriptPath, err)
	}

	cmd := exec.CommandContext(ctx, r.python, entry)
	cmd.Dir = spec.SourceDir
	raw, err := cmd.CombinedOutput()
	out := executor.Output{Logs: splitLines(raw)}
	if err != nil {
		return out, fmt.Errorf("local command failed: %w", err)
	}
	return out, nil
}

func splitLines(raw []byte) []string {
	var lines []string
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines
}
