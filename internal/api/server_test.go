package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Gallantly5399/runmesh/internal/api"
	"github.com/Gallantly5399/runmesh/internal/domain"
	"github.com/Gallantly5399/runmesh/internal/executor/local"
	"github.com/Gallantly5399/runmesh/internal/scheduler"
	"github.com/Gallantly5399/runmesh/internal/store"
)

func TestEndToEndSubmitAndFetchRun(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "task.py"), []byte("print('sum=55')\n"), 0600); err != nil {
		t.Fatalf("write task.py: %v", err)
	}

	st := store.NewMemoryStore()
	sched := scheduler.New(st, local.New("local", "python3"))
	handler := api.NewServer(st, sched).Handler()

	ctx, cancel := context.WithCancel(context.Background())
	loopDone := make(chan struct{})
	go func() {
		defer close(loopDone)
		sched.Start(ctx)
	}()
	defer func() {
		cancel()
		<-loopDone
	}()

	// 1. Health check.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/health", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/health = %d, want 200", rec.Code)
	}

	// 2. Reject non-localhost host header.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "http://evil.example/api/health", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-localhost = %d, want 403", rec.Code)
	}

	// 3. Submit a valid run.
	body, _ := json.Marshal(domain.Spec{
		RequestKey: "e2e-001",
		Experiment: "CHECK-001",
		Title:      "End to end smoke test",
		Resource:   domain.ResourceCPU,
		SourceDir:  dir,
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/runs", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://127.0.0.1:5173")
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("POST /api/runs = %d (%s), want 202", rec.Code, rec.Body.String())
	}

	var accepted struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &accepted); err != nil || accepted.ID == "" {
		t.Fatalf("invalid accepted response: %s", rec.Body.String())
	}

	// 4. Poll GET /api/runs/{id} until execution finishes.
	var run domain.Run
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/runs/"+accepted.ID, nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /api/runs/{id} = %d, want 200", rec.Code)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &run); err != nil {
			t.Fatalf("decode run: %v", err)
		}
		if run.IsTerminal() {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	if run.State != domain.StateSucceeded || run.Result != domain.ResultReady {
		t.Fatalf("final run = (state=%s result=%s events=%+v), want (succeeded, ready)", run.State, run.Result, run.Events)
	}
	if len(run.Logs) != 1 || run.Logs[0] != "sum=55" {
		t.Fatalf("Logs = %q, want [sum=55]", run.Logs)
	}

	// 5. Invalid payload returns 422.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/runs", bytes.NewBufferString(`{"requestKey":""}`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid spec = %d, want 422", rec.Code)
	}
}

func TestWebFSAndOriginGuard(t *testing.T) {
	st := store.NewMemoryStore()
	sched := scheduler.New(st, local.New("local", "python3"))
	web := fstest.MapFS{
		"index.html": {Data: []byte("<!doctype html><title>RunMesh</title>")},
	}
	handler := api.NewServer(st, sched, api.WithWebFS(web)).Handler()

	// Root serves static index.html.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "RunMesh") {
		t.Fatalf("GET / = %d (%q), want 200 with RunMesh HTML", rec.Code, rec.Body.String())
	}

	// Cross-site POST Origin is rejected with 403.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/runs", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example")
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site POST Origin = %d, want 403", rec.Code)
	}
}

// limitRecorder is a RunReader that remembers the limit passed to ListRuns.
type limitRecorder struct {
	*store.MemoryStore
	limit int
}

func (r *limitRecorder) ListRuns(ctx context.Context, limit int) ([]domain.Run, error) {
	r.limit = limit
	return r.MemoryStore.ListRuns(ctx, limit)
}

func TestListRunsLimitsAndEncodesEmptyList(t *testing.T) {
	reader := &limitRecorder{MemoryStore: store.NewMemoryStore()}
	handler := api.NewServer(reader, nil).Handler()

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/runs", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/runs = %d, want 200", rec.Code)
	}
	if reader.limit != 200 {
		t.Errorf("ListRuns() limit = %d, want 200", reader.limit)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"runs":[]}` {
		t.Errorf("body = %s, want {\"runs\":[]}", got)
	}
}
