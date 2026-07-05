package handlers

import (
	"encoding/json"
	"net/http"
	"quiz-app/backend/db"
	"quiz-app/backend/models"
	"quiz-app/backend/services"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func ListDataSources(w http.ResponseWriter, r *http.Request) {
	folderID, _ := strconv.Atoi(chi.URLParam(r, "fid"))
	var sources []models.DataSource
	db.DB.Where("folder_id = ?", folderID).Find(&sources)
	jsonOK(w, sources)
}

func ImportDataSource(w http.ResponseWriter, r *http.Request) {
	folderID, _ := strconv.Atoi(chi.URLParam(r, "fid"))
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		FilePath    string `json:"file_path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	ds, err := services.ImportJSON(uint(folderID), body.Name, body.Description, body.FilePath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonOK(w, ds)
}

func DeleteDataSource(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var qIDs []uint
	db.DB.Model(&models.Question{}).Where("data_source_id = ?", id).Pluck("id", &qIDs)
	if len(qIDs) > 0 {
		db.DB.Where("question_id IN ?", qIDs).Delete(&models.FlaggedQuestion{})
	}
	db.DB.Where("data_source_id = ?", id).Delete(&models.Choice{})
	db.DB.Where("data_source_id = ?", id).Delete(&models.Question{})
	db.DB.Delete(&models.DataSource{}, id)
	w.WriteHeader(http.StatusNoContent)
}

func ListQuestions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	datasource := q.Get("datasource")
	topic := q.Get("topic")
	wrongOnly := q.Get("wrong_only") == "true"
	flaggedOnly := q.Get("flagged_only") == "true"
	folder := q.Get("folder")
	limit, _ := strconv.Atoi(q.Get("limit"))

	tx := db.DB.Preload("Choices")
	if datasource != "" {
		tx = tx.Where("data_source_id = ?", datasource)
	}
	if folder != "" {
		tx = tx.Where(`data_source_id IN (SELECT id FROM data_sources WHERE folder_id = ?)`, folder)
	}
	if topic != "" {
		tx = tx.Where("topic = ?", topic)
	}
	if wrongOnly {
		tx = tx.Where(`id IN (
			SELECT question_id FROM responses WHERE is_correct = 0
		) AND id NOT IN (
			SELECT question_id FROM responses WHERE is_correct = 1
		)`)
	}
	if flaggedOnly {
		if folder != "" {
			tx = tx.Where(`id IN (
				SELECT DISTINCT fq.question_id FROM flagged_questions fq
				JOIN attempts a ON a.id = fq.attempt_id
				WHERE a.folder_id = ?
			)`, folder)
		} else {
			tx = tx.Where(`id IN (SELECT DISTINCT question_id FROM flagged_questions)`)
		}
	}
	if limit > 0 {
		tx = tx.Order("RANDOM()").Limit(limit)
	}

	var questions []models.Question
	tx.Find(&questions)
	jsonOK(w, questions)
}

func ListTopics(w http.ResponseWriter, r *http.Request) {
	datasource := r.URL.Query().Get("datasource")
	var topics []string
	tx := db.DB.Model(&models.Question{}).Distinct("topic").Where("topic != ''")
	if datasource != "" {
		tx = tx.Where("data_source_id = ?", datasource)
	}
	tx.Pluck("topic", &topics)
	jsonOK(w, topics)
}
