package handlers

import (
	"net/http"
	"notable-llm/backend/services"
)

// StartEphemeralAttempt starts a quick quiz.
func (a *API) StartEphemeralAttempt(w http.ResponseWriter, r *http.Request) {
	var in services.QuickAttemptInput
	if !decode(w, r, &in) {
		return
	}
	attempt, err := a.attempts.StartQuick(r.Context(), idParam(r, "fid"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, attempt)
}

// GetAttempt returns an attempt with its questions and answers, for resuming.
func (a *API) GetAttempt(w http.ResponseWriter, r *http.Request) {
	detail, err := a.attempts.Detail(r.Context(), idParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, detail)
}

// ListActiveAttempts returns a notebook's unfinished attempts (resume list).
func (a *API) ListActiveAttempts(w http.ResponseWriter, r *http.Request) {
	active, err := a.attempts.ListActive(r.Context(), idParam(r, "fid"))
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, active)
}

// DeleteAttempt abandons an attempt.
func (a *API) DeleteAttempt(w http.ResponseWriter, r *http.Request) {
	if err := a.attempts.Delete(r.Context(), idParam(r, "id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) SubmitResponse(w http.ResponseWriter, r *http.Request) {
	var in services.AnswerInput
	if !decode(w, r, &in) {
		return
	}
	res, err := a.attempts.Answer(r.Context(), idParam(r, "id"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, res)
}

func (a *API) CompleteAttempt(w http.ResponseWriter, r *http.Request) {
	detail, err := a.attempts.Complete(r.Context(), idParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, detail)
}
