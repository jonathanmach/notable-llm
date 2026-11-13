package handlers

import (
	"encoding/json"
	"net/http"
	"quiz-app/backend/db"
	"quiz-app/backend/models"
	"strconv"
	"time"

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
	// The database assigns the id and creation time, never the client.
	f.ID = 0
	f.CreatedAt = time.Time{}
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
	if f.ParentID != nil {
		if *f.ParentID == f.ID {
			http.Error(w, "folder cannot be its own parent", http.StatusBadRequest)
			return
		}
		if folderCycle(f.ID, *f.ParentID) {
			http.Error(w, "move would create a cycle", http.StatusBadRequest)
			return
		}
	}
	db.DB.Save(&f)
	jsonOK(w, f)
}

// folderCycle returns true if setting newParent as parent of id would create a
// cycle — i.e. id already appears in newParent's ancestor chain.
func folderCycle(id, newParent uint) bool {
	cur := newParent
	for i := 0; i < 1000; i++ {
		if cur == id {
			return true
		}
		var parent *uint
		row := db.DB.Model(&models.Folder{}).Select("parent_id").Where("id = ?", cur).Row()
		if err := row.Scan(&parent); err != nil || parent == nil {
			return false
		}
		cur = *parent
	}
	return true
}

// collectFolderSubtree returns id and all descendant folder ids.
func collectFolderSubtree(root uint) []uint {
	all := []uint{root}
	frontier := []uint{root}
	for len(frontier) > 0 {
		var next []uint
		db.DB.Model(&models.Folder{}).Where("parent_id IN ?", frontier).Pluck("id", &next)
		if len(next) == 0 {
			break
		}
		all = append(all, next...)
		frontier = next
	}
	return all
}

func DeleteFolder(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	folderIDs := collectFolderSubtree(uint(id))

	// Cascade: delete questions + choices for each data source in the subtree
	var dsIDs []uint
	db.DB.Model(&models.DataSource{}).Where("folder_id IN ?", folderIDs).Pluck("id", &dsIDs)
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
	db.DB.Model(&models.Quiz{}).Where("folder_id IN ?", folderIDs).Pluck("id", &quizIDs)
	if len(quizIDs) > 0 {
		db.DB.Where("quiz_id IN ?", quizIDs).Delete(&models.QuizQuestion{})
		db.DB.Where("id IN ?", quizIDs).Delete(&models.Quiz{})
	}

	// Cascade: delete attempts and their responses
	var attemptIDs []uint
	db.DB.Model(&models.Attempt{}).Where("folder_id IN ?", folderIDs).Pluck("id", &attemptIDs)
	if len(attemptIDs) > 0 {
		db.DB.Where("attempt_id IN ?", attemptIDs).Delete(&models.Response{})
		db.DB.Where("attempt_id IN ?", attemptIDs).Delete(&models.AttemptQ{})
		db.DB.Where("attempt_id IN ?", attemptIDs).Delete(&models.FlaggedQuestion{})
		db.DB.Where("id IN ?", attemptIDs).Delete(&models.Attempt{})
	}

	db.DB.Where("folder_id IN ?", folderIDs).Delete(&models.DataSourceFolder{})
	db.DB.Where("id IN ?", folderIDs).Delete(&models.Folder{})
	w.WriteHeader(http.StatusNoContent)
}
