package domain

import (
	"fmt"
)

type FaultKind string

const (
	FaultMissing    FaultKind = "missing"
	FaultPermission FaultKind = "permission"
	FaultWorkflow   FaultKind = "workflow"
	FaultRevision   FaultKind = "revision"
	FaultUniqueness FaultKind = "uniqueness"
	FaultValidation FaultKind = "validation"
)

type Fault struct {
	Kind    FaultKind
	Message string
}

func (e *Fault) Error() string { return e.Message }

func (e *Fault) Is(target error) bool {
	other, ok := target.(*Fault)
	return ok && e.Kind == other.Kind
}

var (
	ErrNotFound          = &Fault{Kind: FaultMissing, Message: "resource not found"}
	ErrForbidden         = &Fault{Kind: FaultPermission, Message: "operation forbidden"}
	ErrInvalidTransition = &Fault{Kind: FaultWorkflow, Message: "invalid state transition"}
	ErrConflict          = &Fault{Kind: FaultRevision, Message: "version conflict"}
	ErrDuplicate         = &Fault{Kind: FaultUniqueness, Message: "duplicate resource"}
	ErrInvalidInput      = &Fault{Kind: FaultValidation, Message: "invalid input"}
)

type FieldViolation struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationError struct {
	Code       string
	Message    string
	Violations []FieldViolation
}

func (e *ValidationError) Error() string { return e.Message }

func (e *ValidationError) Unwrap() error { return ErrInvalidInput }

func NewValidationError(code, message, field, detail string) error {
	return &ValidationError{
		Code:    code,
		Message: message,
		Violations: []FieldViolation{{
			Field: field, Message: detail,
		}},
	}
}

type ConflictError struct {
	Resource string
	Expected Version
	Actual   Version
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("%s version conflict: expected %d, actual %d", e.Resource, e.Expected, e.Actual)
}

func (e *ConflictError) Unwrap() error { return ErrConflict }

type StateError struct {
	Entity string
	From   string
	To     string
}

func (e *StateError) Error() string {
	return fmt.Sprintf("%s cannot transition from %s to %s", e.Entity, e.From, e.To)
}

func (e *StateError) Unwrap() error { return ErrInvalidTransition }
