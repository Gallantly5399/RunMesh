package local_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Gallantly5399/runmesh/internal/domain"
	"github.com/Gallantly5399/runmesh/internal/executor/local"
)

func TestLocalRunnerExecutesScriptAndCapturesLogs(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "task.py")
	if err := os.WriteFile(script, []byte("print('hello from runmesh')\nprint(sum(i*i for i in range(1, 6)))\n"), 0600); err != nil {
		t.Fatalf("write script: %v", err)
	}

	r := local.New("local", "python3")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	out, err := r.Run(ctx, domain.Run{ID: "r1"}, domain.Spec{SourceDir: dir})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if len(out.Logs) != 2 || out.Logs[0] != "hello from runmesh" || out.Logs[1] != "55" {
		t.Fatalf("Logs = %q, want [hello from runmesh 55]", out.Logs)
	}
}

func TestLocalRunnerRejectsRelativeSourceOrEscapeEntry(t *testing.T) {
	r := local.New("local", "python3")
	ctx := context.Background()

	if _, err := r.Run(ctx, domain.Run{}, domain.Spec{SourceDir: "relative/dir"}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("relative sourceDir error = %v, want ErrInvalidInput", err)
	}

	dir := t.TempDir()
	spec := domain.Spec{SourceDir: dir, Options: domain.Options{Entry: "../escape.py"}}
	if _, err := r.Run(ctx, domain.Run{}, spec); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("escape entry error = %v, want ErrInvalidInput", err)
	}
}
