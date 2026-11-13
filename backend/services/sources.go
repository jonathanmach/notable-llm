package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"quiz-app/backend/models"
	"quiz-app/backend/opt"
	"quiz-app/backend/store"
	"time"
)

// Sources manages sources (models.DataSource): question banks inside a
// notebook, optionally placed in a group.
type Sources struct {
	store *store.Store
}

func NewSources(s *store.Store) *Sources { return &Sources{store: s} }

func (s *Sources) List(ctx context.Context, notebookID uint) ([]models.DataSource, error) {
	return s.store.Sources.List(ctx, notebookID)
}

func (s *Sources) Get(ctx context.Context, id uint) (*models.DataSource, error) {
	return s.store.Sources.Get(ctx, id)
}

// QuestionInput is one question in the import format (see agents.md).
// Correct is a 0-based index into Options.
type QuestionInput struct {
	ID          string   `json:"id"`
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation string   `json:"explanation"`
	Topic       string   `json:"topic"`
	Flagged     bool     `json:"flagged"`
}

var choiceLabels = []string{"A", "B", "C", "D", "E", "F"}

type ImportSourceInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	FilePath    string `json:"file_path"`
	ParentID    *uint  `json:"parent_id"` // group to place the source in
}

// ImportFile creates a source in a notebook from a JSON file of
// QuestionInput on the server's disk.
func (s *Sources) ImportFile(ctx context.Context, notebookID uint, in ImportSourceInput) (*models.DataSource, error) {
	if in.ParentID != nil {
		parent, err := s.store.Groups.Get(ctx, *in.ParentID)
		if errors.Is(err, ErrNotFound) || (err == nil && parent.FolderID != notebookID) {
			return nil, invalid("invalid parent")
		}
		if err != nil {
			return nil, err
		}
	}

	f, err := os.Open(in.FilePath)
	if err != nil {
		return nil, invalid("cannot open file: %v", err)
	}
	defer f.Close()
	var items []QuestionInput
	if err := json.NewDecoder(f).Decode(&items); err != nil {
		return nil, invalid("invalid JSON: %v", err)
	}
	if problems := ValidateQuestions(items); len(problems) > 0 {
		return nil, invalidItems(problems)
	}

	ds := &models.DataSource{
		FolderID:           notebookID,
		DataSourceFolderID: in.ParentID,
		Name:               in.Name,
		Description:        in.Description,
		FilePath:           in.FilePath,
		Format:             "json",
		ImportedAt:         time.Now(),
	}
	// Create the source and all its questions together: a failure part way
	// through must not leave a half-imported source behind.
	err = s.store.InTx(ctx, func(tx *store.Store) error {
		if err := tx.Sources.Create(ctx, ds); err != nil {
			return fmt.Errorf("create datasource: %w", err)
		}
		for _, it := range items {
			q := &models.Question{
				DataSourceID: ds.ID,
				Content:      it.Question,
				Explanation:  it.Explanation,
				Topic:        it.Topic,
				Type:         "mcq",
				Flagged:      it.Flagged,
			}
			for i, opt := range it.Options {
				label := "?"
				if i < len(choiceLabels) {
					label = choiceLabels[i]
				}
				q.Choices = append(q.Choices, models.Choice{Label: label, Content: opt, IsCorrect: i == it.Correct})
			}
			if err := tx.Questions.Create(ctx, q); err != nil {
				return fmt.Errorf("create question: %w", err)
			}
		}
		ds.QuestionCount = len(items)
		if err := tx.Sources.Save(ctx, ds); err != nil {
			return fmt.Errorf("save datasource: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ds, nil
}

// UpdateSourceInput changes only the fields that are Set. GroupID set to nil
// takes the source out of its group.
type UpdateSourceInput struct {
	Name        opt.Field[string] `json:"name"`
	Description opt.Field[string] `json:"description"`
	GroupID     opt.Field[*uint]  `json:"data_source_folder_id"`
}

func (s *Sources) Update(ctx context.Context, id uint, in UpdateSourceInput) (*models.DataSource, error) {
	ds, err := s.store.Sources.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.GroupID.Set && in.GroupID.Value != nil {
		g, err := s.store.Groups.Get(ctx, *in.GroupID.Value)
		if errors.Is(err, ErrNotFound) || (err == nil && g.FolderID != ds.FolderID) {
			return nil, invalid("invalid target folder")
		}
		if err != nil {
			return nil, err
		}
	}
	in.Name.Apply(&ds.Name)
	in.Description.Apply(&ds.Description)
	in.GroupID.Apply(&ds.DataSourceFolderID)
	if err := s.store.Sources.Save(ctx, ds); err != nil {
		return nil, fmt.Errorf("save datasource: %w", err)
	}
	return ds, nil
}

// Delete removes a source with its questions. Deleting a missing source is
// not an error.
func (s *Sources) Delete(ctx context.Context, id uint) error {
	return s.store.Sources.DeleteWithQuestions(ctx, []uint{id})
}
