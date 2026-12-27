package domain_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/Gallantly5399/runmesh/internal/domain"
)

func TestRunLifecycleAndHistory(t *testing.T) {
	now := time.Date(2026, 12, 28, 2, 0, 0, 0, time.UTC)
	spec := domain.Spec{
		Experiment: "EXP-001",
		Title:      "Minimal slice test",
		Resource:   domain.ResourceCPU,
	}

	r := domain.NewQueuedRun("r1", spec, now)
	if r.State != domain.StateQueued || r.Result != domain.ResultPending || r.Platform != domain.PlatformAuto {
		t.Fatalf("unexpected initial run: state=%s result=%s platform=%s", r.State, r.Result, r.Platform)
	}
	if r.IsTerminal() {
		t.Fatal("queued run must not be terminal")
	}

	r.State = domain.StateSucceeded
	if !r.IsTerminal() {
		t.Fatal("succeeded run must be terminal")
	}

	for i := 0; i < domain.MaxEvents+10; i++ {
		r.AddEvent(now.Add(time.Duration(i)*time.Second), fmt.Sprintf("evt-%d", i))
	}
	if len(r.Events) != domain.MaxEvents {
		t.Fatalf("len(Events) = %d, want %d", len(r.Events), domain.MaxEvents)
	}

	r.AppendLog("")
	if len(r.Logs) != 0 {
		t.Fatalf("empty log must be ignored, got %d", len(r.Logs))
	}
	for i := 0; i < domain.MaxLogs+5; i++ {
		r.AppendLog(fmt.Sprintf("line-%d", i))
	}
	if len(r.Logs) != domain.MaxLogs {
		t.Fatalf("len(Logs) = %d, want %d", len(r.Logs), domain.MaxLogs)
	}
}
