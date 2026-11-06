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

func ListDataSourceFolders(w http.ResponseWriter, r *http.Request) {
	folderID, _ := strconv.Atoi(chi.URLParam(r, "fid"))
	var out []models.DataSourceFolder
	db.DB.Where("folder_id = ?", folderID).Order("id asc").Find(&out)
	jsonOK(w, out)
}

func CreateDataSourceFolder(w http.ResponseWriter, r *http.Request) {
	folderID, _ := strconv.Atoi(chi.URLParam(r, "fid"))
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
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
	f := models.DataSourceFolder{
		FolderID:    uint(folderID),
		ParentID:    body.ParentID,
		Name:        body.Name,
		Description: body.Description,
		CreatedAt:   time.Now(),
	}
	db.DB.Create(&f)
	jsonOK(w, f)
}

func UpdateDataSourceFolder(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var f models.DataSourceFolder
	if err := db.DB.First(&f, id).Error; err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	var body struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		ParentID    *uint   `json:"parent_id"`
		ClearParent bool    `json:"clear_parent"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if body.Name != nil {
		f.Name = *body.Name
	}
	if body.Description != nil {
		f.Description = *body.Description
	}
	if body.ClearParent {
		f.ParentID = nil
	} else if body.ParentID != nil {
		if *body.ParentID == f.ID {
			http.Error(w, "folder cannot be its own parent", http.StatusBadRequest)
			return
		}
		var parent models.DataSourceFolder
		if err := db.DB.First(&parent, *body.ParentID).Error; err != nil || parent.FolderID != f.FolderID {
			http.Error(w, "invalid parent", http.StatusBadRequest)
			return
		}
		if dsFolderCycle(f.ID, *body.ParentID) {
			http.Error(w, "move would create a cycle", http.StatusBadRequest)
			return
		}
		f.ParentID = body.ParentID
	}
	db.DB.Save(&f)
	jsonOK(w, f)
}

func DeleteDataSourceFolder(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	cascade := r.URL.Query().Get("cascade") == "true"

	var f models.DataSourceFolder
	if err := db.DB.First(&f, id).Error; err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	subtree := collectDataSourceFolderSubtree(uint(id))

	// Count contents
	var childFolderCount, dsCount int64
	db.DB.Model(&models.DataSourceFolder{}).Where("id IN ? AND id != ?", subtree, id).Count(&childFolderCount)
	db.DB.Model(&models.DataSource{}).Where("data_source_folder_id IN ?", subtree).Count(&dsCount)

	if !cascade && (childFolderCount > 0 || dsCount > 0) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]any{
			"error":              "folder not empty",
			"child_folder_count": childFolderCount,
			"datasource_count":   dsCount,
		})
		return
	}

	// Cascade: gather all data sources in the subtree and remove them the same
	// way DeleteDataSource does.
	var dsIDs []uint
	db.DB.Model(&models.DataSource{}).Where("data_source_folder_id IN ?", subtree).Pluck("id", &dsIDs)
	if len(dsIDs) > 0 {
		var qIDs []uint
		db.DB.Model(&models.Question{}).Where("data_source_id IN ?", dsIDs).Pluck("id", &qIDs)
		if len(qIDs) > 0 {
			db.DB.Where("question_id IN ?", qIDs).Delete(&models.FlaggedQuestion{})
			db.DB.Where("question_id IN ?", qIDs).Delete(&models.Choice{})
		}
		db.DB.Where("data_source_id IN ?", dsIDs).Delete(&models.Question{})
		db.DB.Where("id IN ?", dsIDs).Delete(&models.DataSource{})
	}
	db.DB.Where("id IN ?", subtree).Delete(&models.DataSourceFolder{})
	w.WriteHeader(http.StatusNoContent)
}

// dsFolderCycle returns true if setting newParent as parent of id would create a cycle.
func dsFolderCycle(id, newParent uint) bool {
	cur := newParent
	for i := 0; i < 1000; i++ {
		if cur == id {
			return true
		}
		var parent *uint
		row := db.DB.Model(&models.DataSourceFolder{}).Select("parent_id").Where("id = ?", cur).Row()
		if err := row.Scan(&parent); err != nil || parent == nil {
			return false
		}
		cur = *parent
	}
	return true
}

// collectDataSourceFolderSubtree returns id and all descendant data-source-folder ids.
func collectDataSourceFolderSubtree(root uint) []uint {
	all := []uint{root}
	frontier := []uint{root}
	for len(frontier) > 0 {
		var next []uint
		db.DB.Model(&models.DataSourceFolder{}).Where("parent_id IN ?", frontier).Pluck("id", &next)
		if len(next) == 0 {
			break
		}
		all = append(all, next...)
		frontier = next
	}
	return all
}

// expandDataSourceFolders takes a list of DataSourceFolder ids and returns
// the ids of every DataSource that lives anywhere in their subtree.
func expandDataSourceFolders(ids []int) []uint {
	if len(ids) == 0 {
		return nil
	}
	seed := make([]uint, 0, len(ids))
	for _, v := range ids {
		if v > 0 {
			seed = append(seed, uint(v))
		}
	}
	if len(seed) == 0 {
		return nil
	}
	all := append([]uint{}, seed...)
	frontier := seed
	for len(frontier) > 0 {
		var next []uint
		db.DB.Model(&models.DataSourceFolder{}).Where("parent_id IN ?", frontier).Pluck("id", &next)
		if len(next) == 0 {
			break
		}
		all = append(all, next...)
		frontier = next
	}
	var dsIDs []uint
	db.DB.Model(&models.DataSource{}).Where("data_source_folder_id IN ?", all).Pluck("id", &dsIDs)
	return dsIDs
}
