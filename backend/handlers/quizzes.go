package handlers

import (
	"net/http"
	"quiz-app/backend/services"
)

func (a *API) ListQuizzes(w http.ResponseWriter, r *http.Request) {
	quizzes, err := a.quizzes.List(r.Context(), idParam(r, "fid"))
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, quizzes)
}

func (a *API) CreateQuiz(w http.ResponseWriter, r *http.Request) {
	var in services.CreateQuizInput
	if !decode(w, r, &in) {
		return
	}
	quiz, err := a.quizzes.Create(r.Context(), idParam(r, "fid"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, quiz)
}

func (a *API) DeleteQuiz(w http.ResponseWriter, r *http.Request) {
	if err := a.quizzes.Delete(r.Context(), idParam(r, "id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) GetQuizWithQuestions(w http.ResponseWriter, r *http.Request) {
	detail, err := a.quizzes.Get(r.Context(), idParam(r, "id"))
	if err != nil {
		writeError(w, err)
		return
	}
	jsonOK(w, detail)
}
