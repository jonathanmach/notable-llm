package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"quiz-app/backend/db"
	"quiz-app/backend/models"
	"quiz-app/backend/services"
	"quiz-app/backend/store"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func parseIDList(s string) []int {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	ids := make([]int, 0, len(parts))
	for _, p := range parts {
		if id, err := strconv.Atoi(strings.TrimSpace(p)); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

// expandDataSourceFolders returns the ids of every source inside the given
// groups. Temporary: used by handlers that haven't moved to services yet.
func expandDataSourceFolders(ids []int) []uint {
	var groupIDs []uint
	for _, v := range ids {
		if v > 0 {
			groupIDs = append(groupIDs, uint(v))
		}
	}
	out, _ := store.New(db.DB).Groups.SourceIDsUnder(context.Background(), groupIDs)
	return out
}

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
		ParentID    *uint  `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if body.ParentID != nil {
		var parent models.DataSourceFolder
		if err := db.DB.First(&parent, *body.ParentID).Error; err != nil || parent.FolderID != uint(folderID) {
			http.Error(w, "invalid parent", http.StatusBadRequest)
			return
		}
	}
	ds, err := services.ImportJSON(uint(folderID), body.Name, body.Description, body.FilePath, body.ParentID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonOK(w, ds)
}

func UpdateDataSource(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var ds models.DataSource
	if err := db.DB.First(&ds, id).Error; err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	var body struct {
		Name               *string `json:"name"`
		Description        *string `json:"description"`
		DataSourceFolderID *uint   `json:"data_source_folder_id"`
		ClearFolder        bool    `json:"clear_folder"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if body.Name != nil {
		ds.Name = *body.Name
	}
	if body.Description != nil {
		ds.Description = *body.Description
	}
	if body.ClearFolder {
		ds.DataSourceFolderID = nil
	} else if body.DataSourceFolderID != nil {
		var parent models.DataSourceFolder
		if err := db.DB.First(&parent, *body.DataSourceFolderID).Error; err != nil || parent.FolderID != ds.FolderID {
			http.Error(w, "invalid target folder", http.StatusBadRequest)
			return
		}
		ds.DataSourceFolderID = body.DataSourceFolderID
	}
	db.DB.Save(&ds)
	jsonOK(w, ds)
}

func DeleteDataSource(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var qIDs []uint
	db.DB.Model(&models.Question{}).Where("data_source_id = ?", id).Pluck("id", &qIDs)
	if len(qIDs) > 0 {
		db.DB.Where("question_id IN ?", qIDs).Delete(&models.FlaggedQuestion{})
		db.DB.Where("question_id IN ?", qIDs).Delete(&models.Choice{})
	}
	db.DB.Where("data_source_id = ?", id).Delete(&models.Question{})
	db.DB.Delete(&models.DataSource{}, id)
	w.WriteHeader(http.StatusNoContent)
}

func buildFlaggedFilter(folder string) (string, []any) {
	if folder != "" {
		return `(flagged = ? OR id IN (
			SELECT DISTINCT fq.question_id FROM flagged_questions fq
			JOIN attempts a ON a.id = fq.attempt_id
			WHERE a.folder_id = ?
		))`, []any{true, folder}
	}
	return `(flagged = ? OR id IN (SELECT DISTINCT question_id FROM flagged_questions))`, []any{true}
}

func ListQuestions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	dsIDs := parseIDList(q.Get("datasource"))
	dsFolderIDs := parseIDList(q.Get("datasource_folder"))
	// topic may repeat (?topic=A&topic=B) to match any of several topics.
	var topics []string
	for _, t := range q["topic"] {
		if t != "" {
			topics = append(topics, t)
		}
	}
	wrongOnly := q.Get("wrong_only") == "true"
	flaggedOnly := q.Get("flagged_only") == "true"
	folder := q.Get("folder")
	limit, _ := strconv.Atoi(q.Get("limit"))
	combinator := strings.ToLower(q.Get("filter_combinator"))
	if combinator != "or" {
		combinator = "and"
	}

	if expanded := expandDataSourceFolders(dsFolderIDs); len(expanded) > 0 {
		for _, v := range expanded {
			dsIDs = append(dsIDs, int(v))
		}
	}

	tx := db.DB.Preload("Choices")
	if len(dsIDs) > 0 {
		tx = tx.Where("data_source_id IN ?", dsIDs)
	}
	if folder != "" {
		tx = tx.Where(`data_source_id IN (SELECT id FROM data_sources WHERE folder_id = ?)`, folder)
	}
	if len(topics) > 0 {
		tx = tx.Where("topic IN ?", topics)
	}
	wrongSQL := `id IN (
		SELECT question_id FROM responses WHERE is_correct = 0
	) AND id NOT IN (
		SELECT question_id FROM responses WHERE is_correct = 1
	)`
	flaggedSQL, flaggedArgs := buildFlaggedFilter(folder)
	switch {
	case wrongOnly && flaggedOnly && combinator == "or":
		tx = tx.Where("(("+wrongSQL+") OR "+flaggedSQL+")", flaggedArgs...)
	case wrongOnly && flaggedOnly:
		tx = tx.Where(wrongSQL).Where(flaggedSQL, flaggedArgs...)
	case wrongOnly:
		tx = tx.Where(wrongSQL)
	case flaggedOnly:
		tx = tx.Where(flaggedSQL, flaggedArgs...)
	}
	if limit > 0 {
		tx = tx.Order("RANDOM()").Limit(limit)
	}

	var questions []models.Question
	tx.Find(&questions)
	jsonOK(w, questions)
}

func ListTopics(w http.ResponseWriter, r *http.Request) {
	dsIDs := parseIDList(r.URL.Query().Get("datasource"))
	dsFolderIDs := parseIDList(r.URL.Query().Get("datasource_folder"))
	if expanded := expandDataSourceFolders(dsFolderIDs); len(expanded) > 0 {
		for _, v := range expanded {
			dsIDs = append(dsIDs, int(v))
		}
	}
	var topics []string
	tx := db.DB.Model(&models.Question{}).Distinct("topic").Where("topic != ''")
	if len(dsIDs) > 0 {
		tx = tx.Where("data_source_id IN ?", dsIDs)
	}
	tx.Pluck("topic", &topics)
	jsonOK(w, topics)
}
