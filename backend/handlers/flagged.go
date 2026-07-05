package handlers

import (
	"encoding/json"
	"net/http"
	"quiz-app/backend/db"
	"quiz-app/backend/models"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func CreateFlag(w http.ResponseWriter, r *http.Request) {
	aid, _ := strconv.Atoi(chi.URLParam(r, "aid"))
	var body struct {
		QuestionID uint `json:"question_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	flag := models.FlaggedQuestion{AttemptID: uint(aid), QuestionID: body.QuestionID}
	if err := db.DB.Where(models.FlaggedQuestion{AttemptID: uint(aid), QuestionID: body.QuestionID}).
		FirstOrCreate(&flag).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(flag)
}

func DeleteFlag(w http.ResponseWriter, r *http.Request) {
	aid, _ := strconv.Atoi(chi.URLParam(r, "aid"))
	qid, _ := strconv.Atoi(chi.URLParam(r, "qid"))
	db.DB.Where("attempt_id = ? AND question_id = ?", aid, qid).
		Delete(&models.FlaggedQuestion{})
	w.WriteHeader(http.StatusNoContent)
}
