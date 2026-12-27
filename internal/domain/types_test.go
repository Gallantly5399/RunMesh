package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Gallantly5399/runmesh/internal/domain"
)

func TestTypedErrorUnwrapping(t *testing.T) {
	t.Run("ValidationError matches ErrInvalidInput", func(t *testing.T) {
		err := domain.Invalidf("bad field %q", "resource")
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("errors.Is(%v, ErrInvalidInput) = false, want true", err)
		}
		if err.Error() != `bad field "resource"` {
			t.Errorf("Error() = %q, want %q", err.Error(), `bad field "resource"`)
		}
	})

	t.Run("ConflictError matches ErrConflict", func(t *testing.T) {
		err := domain.Conflictf("run %s is already held", "abc")
		if !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("errors.Is(%v, ErrConflict) = false, want true", err)
		}
		if err.Error() != "run abc is already held" {
			t.Errorf("Error() = %q, want %q", err.Error(), "run abc is already held")
		}
	})
}

func TestPlatformHelpers(t *testing.T) {
	tests := []struct {
		name   string
		p      domain.Platform
		auto   bool
		target bool
	}{
		{"empty defaults to auto", "", true, false},
		{"explicit auto", domain.PlatformAuto, true, false},
		{"simple lowercase name", "local", false, true},
		{"hyphen and digit name", "lab-node-2", false, true},
		{"underscore name", "aws_a100_01", false, true},
		{"uppercase rejected", "Local", false, false},
		{"leading hyphen rejected", "-node1", false, false},
		{"leading underscore rejected", "_node1", false, false},
		{"space rejected", "lab node", false, false},
		{"slash rejected", "lab/node", false, false},
		{"max length accepted", domain.Platform(strings.Repeat("a", domain.MaxPlatformIDLen)), false, true},
		{"overlong rejected", domain.Platform(strings.Repeat("a", domain.MaxPlatformIDLen+1)), false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.p.IsAuto(); got != tt.auto {
				t.Errorf("IsAuto() = %v, want %v", got, tt.auto)
			}
			if got := tt.p.IsValidTarget(); got != tt.target {
				t.Errorf("IsValidTarget() = %v, want %v", got, tt.target)
			}
		})
	}
}

func TestSpecValidate(t *testing.T) {
	validSpec := func() domain.Spec {
		return domain.Spec{
			RequestKey: "req-001",
			Experiment: "EXP-001",
			Title:      "Baseline check",
			Resource:   domain.ResourceCPU,
			Platform:   domain.PlatformAuto,
			SourceDir:  "/tmp/src",
			ResultDir:  "/tmp/res",
		}
	}

	tests := []struct {
		name    string
		mutate  func(*domain.Spec)
		wantErr error
	}{
		{
			name:    "valid auto CPU spec",
			mutate:  func(s *domain.Spec) {},
			wantErr: nil,
		},
		{
			name: "valid pinned GPU timing spec with arbitrary registered machine ID",
			mutate: func(s *domain.Spec) {
				s.Resource = domain.ResourceGPU
				s.Timing = true
				s.Platform = "lab-gpu-2"
			},
			wantErr: nil,
		},
		{
			name: "valid platform allow-list with extensible machine IDs",
			mutate: func(s *domain.Spec) {
				s.Options.Platforms = []domain.Platform{"kaggle", "runpod-a100"}
			},
			wantErr: nil,
		},
		{
			name:    "empty requestKey rejected",
			mutate:  func(s *domain.Spec) { s.RequestKey = "" },
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "overlong requestKey rejected",
			mutate:  func(s *domain.Spec) { s.RequestKey = strings.Repeat("a", 181) },
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "blank experiment rejected",
			mutate:  func(s *domain.Spec) { s.Experiment = "   " },
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "blank title rejected",
			mutate:  func(s *domain.Spec) { s.Title = "" },
			wantErr: domain.ErrInvalidInput,
		},
		{
			name:    "invalid resource rejected",
			mutate:  func(s *domain.Spec) { s.Resource = domain.Resource("tpu") },
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "pinning platform without timing rejected",
			mutate: func(s *domain.Spec) {
				s.Platform = "kaggle"
				s.Timing = false
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "invalid pinned platform syntax rejected",
			mutate: func(s *domain.Spec) {
				s.Timing = true
				s.Platform = "Invalid Host!"
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "auto inside platform allow-list rejected",
			mutate: func(s *domain.Spec) {
				s.Options.Platforms = []domain.Platform{"local", domain.PlatformAuto}
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "explicit accelerator rejected",
			mutate: func(s *domain.Spec) {
				s.Options.Accelerator = "A100"
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "pollMinutes below minimum rejected",
			mutate: func(s *domain.Spec) {
				s.Options.PollMinutes = 1
			},
			wantErr: domain.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := validSpec()
			tt.mutate(&spec)
			err := spec.Validate()
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Validate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
