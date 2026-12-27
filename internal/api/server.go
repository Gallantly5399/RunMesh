package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/Gallantly5399/runmesh/internal/domain"
)

// RunReader reads persisted runs for API queries.
type RunReader interface {
	GetRun(ctx context.Context, id string) (domain.Run, domain.Spec, error)
	ListRuns(ctx context.Context) ([]domain.Run, error)
}

// RunSubmitter validates and enqueues new experiment submissions.
type RunSubmitter interface {
	Submit(ctx context.Context, spec domain.Spec) (string, error)
}

// Server exposes the RunMesh HTTP API.
type Server struct {
	reader    RunReader
	submitter RunSubmitter
}

// NewServer constructs an HTTP API server backed by RunReader and RunSubmitter.
func NewServer(reader RunReader, submitter RunSubmitter) *Server {
	return &Server{reader: reader, submitter: submitter}
}

// Handler returns the configured HTTP handler with localhost-only security middleware.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("POST /api/runs", s.handleSubmitRun)
	mux.HandleFunc("GET /api/runs", s.handleListRuns)
	mux.HandleFunc("GET /api/runs/{id}", s.handleGetRun)
	return localhostGuard(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleSubmitRun(w http.ResponseWriter, r *http.Request) {
	var spec domain.Spec
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&spec); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	id, err := s.submitter.Submit(r.Context(), spec)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidInput), errors.Is(err, domain.ErrRequestKeyConflict):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		default:
			log.Printf("api: submit run failed: %v", err)
			writeError(w, http.StatusInternalServerError, "failed to submit run")
		}
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"id": id})
}

func (s *Server) handleListRuns(w http.ResponseWriter, r *http.Request) {
	runs, err := s.reader.ListRuns(r.Context())
	if err != nil {
		log.Printf("api: list runs failed: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list runs")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"runs": runs})
}

func (s *Server) handleGetRun(w http.ResponseWriter, r *http.Request) {
	run, _, err := s.reader.GetRun(r.Context(), r.PathValue("id"))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusNotFound, "run not found")
			return
		}
		log.Printf("api: get run failed: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to read run")
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func localhostGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != "localhost" && host != "127.0.0.1" && host != "::1" {
			writeError(w, http.StatusForbidden, "localhost access only")
			return
		}
		if r.Method == http.MethodPost && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			writeError(w, http.StatusUnsupportedMediaType, "content type must be application/json")
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("api: write response failed: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"message": msg})
}
