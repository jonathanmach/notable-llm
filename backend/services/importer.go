package services

import (
	"encoding/json"
	"fmt"
	"os"
	"quiz-app/backend/db"
	"quiz-app/backend/models"
	"time"
)

type gcpQuestion struct {
	ID          string   `json:"id"`
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation string   `json:"explanation"`
	Topic       string   `json:"topic"`
	Flagged     bool     `json:"flagged"`
}

var labels = []string{"A", "B", "C", "D", "E", "F"}

func ImportJSON(folderID uint, name, description, filePath string, parentID *uint) (*models.DataSource, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("cannot open file: %w", err)
	}
	defer f.Close()

	var raw []gcpQuestion
	if err := json.NewDecoder(f).Decode(&raw); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	ds := models.DataSource{
		FolderID:           folderID,
		DataSourceFolderID: parentID,
		Name:               name,
		Description:        description,
		FilePath:           filePath,
		Format:             "json",
		ImportedAt:         time.Now(),
	}
	if err := db.DB.Create(&ds).Error; err != nil {
		return nil, fmt.Errorf("create datasource: %w", err)
	}

	for _, q := range raw {
		question := models.Question{
			DataSourceID: ds.ID,
			Content:      q.Question,
			Explanation:  q.Explanation,
			Topic:        q.Topic,
			Type:         "mcq",
			Flagged:      q.Flagged,
		}
		if err := db.DB.Create(&question).Error; err != nil {
			return nil, fmt.Errorf("create question: %w", err)
		}
		for i, opt := range q.Options {
			label := "?"
			if i < len(labels) {
				label = labels[i]
			}
			choice := models.Choice{
				QuestionID: question.ID,
				Label:      label,
				Content:    opt,
				IsCorrect:  i == q.Correct,
			}
			if err := db.DB.Create(&choice).Error; err != nil {
				return nil, fmt.Errorf("create choice: %w", err)
			}
		}
	}

	ds.QuestionCount = len(raw)
	db.DB.Save(&ds)
	return &ds, nil
}
