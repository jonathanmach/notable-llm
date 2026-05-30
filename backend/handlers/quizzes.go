package handlers

import (
	"encoding/json"
	"net/http"
	"quiz-app/backend/db"
	"quiz-app/backend/models"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func ListQuizzes(w http.ResponseWriter, r *http.Request) {
	folderID, _ := strconv.Atoi(chi.URLParam(r, "fid"))
	var quizzes []models.Quiz
	db.DB.Where("folder_id = ?", folderID).Order("created_at desc").Find(&quizzes)

	type quizWithStats struct {
		models.Quiz
		QuestionCount int        `json:"question_count"`
		LastScore     *int       `json:"last_score"`
		LastTotal     *int       `json:"last_total"`
	}

	result := make([]quizWithStats, 0, len(quizzes))
	for _, q := range quizzes {
		var count int64
		db.DB.Model(&models.QuizQuestion{}).Where("quiz_id = ?", q.ID).Count(&count)

		qs := quizWithStats{Quiz: q, QuestionCount: int(count)}

		var lastAttempt models.Attempt
		if err := db.DB.Where("quiz_id = ? AND completed_at IS NOT NULL", q.ID).
			Order("completed_at desc").First(&lastAttempt).Error; err == nil {
			qs.LastScore = &lastAttempt.Score
			qs.LastTotal = &lastAttempt.Total
		}
		result = append(result, qs)
	}
	jsonOK(w, result)
}

func CreateQuiz(w http.ResponseWriter, r *http.Request) {
	folderID, _ := strconv.Atoi(chi.URLParam(r, "fid"))
	var body struct {
		Name        string `json:"name"`
		Mode        string `json:"mode"`
		QuestionIDs []uint `json:"question_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	quiz := models.Quiz{FolderID: uint(folderID), Name: body.Name, Mode: body.Mode}
	db.DB.Create(&quiz)
	for i, qid := range body.QuestionIDs {
		db.DB.Create(&models.QuizQuestion{QuizID: quiz.ID, QuestionID: qid, Position: i})
	}
	jsonOK(w, quiz)
}

func DeleteQuiz(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	db.DB.Where("quiz_id = ?", id).Delete(&models.QuizQuestion{})
	db.DB.Delete(&models.Quiz{}, id)
	w.WriteHeader(http.StatusNoContent)
}

func GetQuizWithQuestions(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var quiz models.Quiz
	if err := db.DB.First(&quiz, id).Error; err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	var qq []models.QuizQuestion
	db.DB.Where("quiz_id = ?", id).Order("position").Find(&qq)

	qids := make([]uint, len(qq))
	for i, q := range qq {
		qids[i] = q.QuestionID
	}

	var questions []models.Question
	if len(qids) > 0 {
		db.DB.Preload("Choices").Where("id IN ?", qids).Find(&questions)
		qmap := make(map[uint]models.Question)
		for _, q := range questions {
			qmap[q.ID] = q
		}
		ordered := make([]models.Question, 0, len(qids))
		for _, id := range qids {
			if q, ok := qmap[id]; ok {
				ordered = append(ordered, q)
			}
		}
		questions = ordered
	}

	jsonOK(w, map[string]any{"quiz": quiz, "questions": questions})
}
