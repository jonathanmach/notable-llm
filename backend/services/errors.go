package services

import (
	"fmt"
	"quiz-app/backend/store"
)

// Domain errors. Services return these (possibly wrapped with fmt.Errorf and
// %w); each caller translates them for its own protocol: handlers into HTTP
// status codes, the MCP server into tool errors. Services never know about
// HTTP.

// ErrNotFound means the thing asked for doesn't exist. It is the store's
// sentinel, re-exported so callers don't need to import the store package.
// Wrap it to name the thing: fmt.Errorf("choice %w", ErrNotFound) → "choice not found".
var ErrNotFound = store.ErrNotFound

// ValidationError means the input breaks a rule. Message is safe to show to
// the user.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

// ConflictError means the request can't be done in the current state (e.g.
// deleting a group that isn't empty). Details explain why.
type ConflictError struct {
	Message string
	Details map[string]any
}

func (e *ConflictError) Error() string { return e.Message }
