package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors shared across domain, storage, scheduling, and API layers.
// Callers should match these using errors.Is so wrapped errors remain recognizable.
var (
	ErrNotFound           = errors.New("not found")
	ErrInvalidInput       = errors.New("invalid input")
	ErrConflict           = errors.New("conflict")
	ErrRequestKeyConflict = errors.New("request key already exists with different spec")
	ErrOptimisticLock     = errors.New("run state changed concurrently")
	ErrInvalidTransition  = errors.New("invalid state transition")
)

// ValidationError carries a caller-facing reason while matching ErrInvalidInput via Unwrap.
type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string { return e.Message }

func (e ValidationError) Unwrap() error { return ErrInvalidInput }

// Invalidf creates a ValidationError formatted with fmt.Sprintf.
func Invalidf(format string, args ...any) error {
	return ValidationError{Message: fmt.Sprintf(format, args...)}
}

// ConflictError carries a caller-facing reason while matching ErrConflict via Unwrap.
type ConflictError struct {
	Message string
}

func (e ConflictError) Error() string { return e.Message }

func (e ConflictError) Unwrap() error { return ErrConflict }

// Conflictf creates a ConflictError formatted with fmt.Sprintf.
func Conflictf(format string, args ...any) error {
	return ConflictError{Message: fmt.Sprintf(format, args...)}
}
