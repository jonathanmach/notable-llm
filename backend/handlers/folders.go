package handlers

import (
	"encoding/json"
	"net/http"
	"quiz-app/backend/db"
	"quiz-app/backend/models"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func ListFolders(w http.ResponseWriter, r *http.Request) {
	var folders []models.Folder
	db.DB.Order("created_at desc").Find(&folders)
	jsonOK(w, folders)
}

func CreateFolder(w http.ResponseWriter, r *http.Request) {
	var f models.Folder
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	db.DB.Create(&f)
	jsonOK(w, f)
}

func UpdateFolder(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var f models.Folder
	if err := db.DB.First(&f, id).Error; err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	json.NewDecoder(r.Body).Decode(&f)
	f.ID = uint(id)
	db.DB.Save(&f)
	jsonOK(w, f)
}

func DeleteFolder(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	// Cascade: delete questions + choices for each data source in this folder
	var dsIDs []uint
	db.DB.Model(&models.DataSource{}).Where("folder_id = ?", id).Pluck("id", &dsIDs)
	if len(dsIDs) > 0 {
		var qIDs []uint
		db.DB.Model(&models.Question{}).Where("data_source_id IN ?", dsIDs).Pluck("id", &qIDs)
		if len(qIDs) > 0 {
			db.DB.Where("question_id IN ?", qIDs).Delete(&models.Choice{})
		}
		db.DB.Where("data_source_id IN ?", dsIDs).Delete(&models.Question{})
		db.DB.Where("id IN ?", dsIDs).Delete(&models.DataSource{})
	}

	// Cascade: delete quizzes and their question links
	var quizIDs []uint
	db.DB.Model(&models.Quiz{}).Where("folder_id = ?", id).Pluck("id", &quizIDs)
	if len(quizIDs) > 0 {
		db.DB.Where("quiz_id IN ?", quizIDs).Delete(&models.QuizQuestion{})
		db.DB.Where("id IN ?", quizIDs).Delete(&models.Quiz{})
	}

	// Cascade: delete attempts and their responses
	var attemptIDs []uint
	db.DB.Model(&models.Attempt{}).Where("folder_id = ?", id).Pluck("id", &attemptIDs)
	if len(attemptIDs) > 0 {
		db.DB.Where("attempt_id IN ?", attemptIDs).Delete(&models.Response{})
		db.DB.Where("attempt_id IN ?", attemptIDs).Delete(&models.AttemptQ{})
		db.DB.Where("attempt_id IN ?", attemptIDs).Delete(&models.FlaggedQuestion{})
		db.DB.Where("id IN ?", attemptIDs).Delete(&models.Attempt{})
	}

	db.DB.Delete(&models.Folder{}, id)
	w.WriteHeader(http.StatusNoContent)
}
