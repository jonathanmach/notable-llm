// Package handlers is the REST layer. A handler parses the request, calls one
// service method, and writes the result or error as HTTP. Business rules and
// queries belong in services and store.
package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"quiz-app/backend/services"
	"strconv"

	"github.com/go-chi/chi/v5"
)

// Services are the dependencies of the REST layer.
type Services struct {
	Notebooks *services.Notebooks
	Groups    *services.Groups
	Sources   *services.Sources
	Questions *services.Questions
	Quizzes   *services.Quizzes
	Attempts  *services.Attempts
	Analytics *services.Analytics
}

// API holds the services that the HTTP handlers call.
type API struct {
	notebooks *services.Notebooks
	groups    *services.Groups
	sources   *services.Sources
	questions *services.Questions
	quizzes   *services.Quizzes
	attempts  *services.Attempts
	analytics *services.Analytics
}

func New(s Services) *API {
	return &API{notebooks: s.Notebooks, groups: s.Groups, sources: s.Sources, questions: s.Questions, quizzes: s.Quizzes, attempts: s.Attempts, analytics: s.Analytics}
}

func jsonOK(w http.ResponseWriter, v any) {
	writeJSON(w, http.StatusOK, v)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError maps a domain error to an HTTP response. Bodies are plain text
// because the frontend shows them to the user as-is; conflicts keep their
// JSON details.
func writeError(w http.ResponseWriter, err error) {
	var invalid *services.ValidationError
	var conflict *services.ConflictError
	switch {
	case errors.Is(err, services.ErrNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.As(err, &invalid):
		http.Error(w, invalid.Message, http.StatusBadRequest)
	case errors.As(err, &conflict):
		body := map[string]any{"error": conflict.Message}
		for k, v := range conflict.Details {
			body[k] = v
		}
		writeJSON(w, http.StatusConflict, body)
	default:
		log.Printf("internal error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

// decode reads a JSON request body into dst, answering 400 if it's malformed.
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return false
	}
	return true
}

// idParam reads a numeric URL parameter. Like the original handlers, a
// malformed id becomes 0, which then simply isn't found.
func idParam(r *http.Request, name string) uint {
	id, _ := strconv.Atoi(chi.URLParam(r, name))
	if id < 0 {
		return 0
	}
	return uint(id)
}
