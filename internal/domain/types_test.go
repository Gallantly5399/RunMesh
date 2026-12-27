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
		platform domain.Platform
		concrete bool
		label    string
	}{
		{domain.PlatformAuto, false, "Auto"},
		{domain.PlatformKaggle, true, "Kaggle"},
		{domain.PlatformJasper, true, "Jasper (havok)"},
		{domain.PlatformLocal, true, "Local"},
		{domain.PlatformColab, true, "Google Colab"},
		{domain.Platform("custom"), false, "custom"},
	}

	for _, tt := range tests {
		t.Run(string(tt.platform), func(t *testing.T) {
			if got := tt.platform.IsConcrete(); got != tt.concrete {
				t.Errorf("IsConcrete() = %v, want %v", got, tt.concrete)
			}
			if got := tt.platform.DisplayName(); got != tt.label {
				t.Errorf("DisplayName() = %q, want %q", got, tt.label)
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
			name: "valid pinned GPU timing spec",
			mutate: func(s *domain.Spec) {
				s.Resource = domain.ResourceGPU
				s.Timing = true
				s.Platform = domain.PlatformColab
			},
			wantErr: nil,
		},
		{
			name: "valid platform allow-list",
			mutate: func(s *domain.Spec) {
				s.Options.Platforms = []domain.Platform{domain.PlatformKaggle, domain.PlatformLocal}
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
				s.Platform = domain.PlatformKaggle
				s.Timing = false
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "unknown pinned platform rejected",
			mutate: func(s *domain.Spec) {
				s.Timing = true
				s.Platform = domain.Platform("mars")
			},
			wantErr: domain.ErrInvalidInput,
		},
		{
			name: "unknown platform in allow-list rejected",
			mutate: func(s *domain.Spec) {
				s.Options.Platforms = []domain.Platform{domain.PlatformLocal, domain.Platform("unknown")}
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
