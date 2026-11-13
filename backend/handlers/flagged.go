package handlers

import "net/http"

func (a *API) CreateFlag(w http.ResponseWriter, r *http.Request) {
	var body struct {
		QuestionID uint `json:"question_id"`
	}
	if !decode(w, r, &body) {
		return
	}
	flag, err := a.attempts.Flag(r.Context(), idParam(r, "aid"), body.QuestionID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, flag)
}

func (a *API) DeleteFlag(w http.ResponseWriter, r *http.Request) {
	if err := a.attempts.Unflag(r.Context(), idParam(r, "aid"), idParam(r, "qid")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
