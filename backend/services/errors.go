package services

import (
	"fmt"
	"notable-llm/backend/store"
	"strings"
)

// Domain errors. Services return these (possibly wrapped with fmt.Errorf and
// %w); each caller translates them for its own protocol: handlers into HTTP
// status codes, the MCP server into tool errors. Services never know about
// HTTP.

// ErrNotFound means the thing asked for doesn't exist. It is the store's
// sentinel, re-exported so callers don't need to import the store package.
// Wrap it to name the thing: fmt.Errorf("choice %w", ErrNotFound) → "choice not found".
var ErrNotFound = store.ErrNotFound

// notFound returns an error that matches ErrNotFound (errors.Is) but carries
// its own message, e.g. one that lists what does exist.
func notFound(format string, args ...any) error {
	return &notFoundError{msg: fmt.Sprintf(format, args...)}
}

type notFoundError struct{ msg string }

func (e *notFoundError) Error() string        { return e.msg }
func (e *notFoundError) Is(target error) bool { return target == ErrNotFound }

// ValidationError means the input breaks a rule. Message is safe to show to
// the user. When the input is a list (e.g. questions to import), Problems
// names each bad item so it can be fixed and sent again.
type ValidationError struct {
	Message  string
	Problems []Problem
}

// Problem is one rule broken by one item of a list input.
type Problem struct {
	Index   int    `json:"index"`        // 0-based position in the list
	ID      string `json:"id,omitempty"` // the item's own id, if it has one
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (p Problem) String() string {
	s := fmt.Sprintf("question %d", p.Index+1)
	if p.ID != "" {
		s += fmt.Sprintf(" (id %q)", p.ID)
	}
	return fmt.Sprintf("%s, %s: %s", s, p.Field, p.Message)
}

// invalidItems builds a ValidationError whose message lists every problem,
// one per line.
func invalidItems(problems []Problem) error {
	lines := make([]string, len(problems))
	for i, p := range problems {
		lines[i] = p.String()
	}
	noun := "problems"
	if len(problems) == 1 {
		noun = "problem"
	}
	return &ValidationError{
		Message:  fmt.Sprintf("%d %s, nothing was saved:\n%s", len(problems), noun, strings.Join(lines, "\n")),
		Problems: problems,
	}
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
