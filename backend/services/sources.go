package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"notable-llm/backend/models"
	"notable-llm/backend/opt"
	"notable-llm/backend/store"
	"strings"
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
	ParentTopic string   `json:"parent_topic"` // topic to put Topic under; optional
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
		_, err := addQuestions(ctx, tx, ds, items, false)
		return err
	})
	if err != nil {
		return nil, err
	}
	return ds, nil
}

// AddQuestionsResult reports what AddQuestions did, or would do for a dry run.
type AddQuestionsResult struct {
	DryRun        bool              `json:"dry_run"`
	Added         int               `json:"added"`
	AddedIDs      []uint            `json:"added_ids,omitempty"` // empty for a dry run
	Skipped       []SkippedQuestion `json:"skipped"`
	QuestionCount int               `json:"question_count"` // in the source afterwards
}

// SkippedQuestion is an input question that was already in the source.
type SkippedQuestion struct {
	Index      int    `json:"index"` // 0-based position in the input
	ID         string `json:"id,omitempty"`
	Reason     string `json:"reason"`
	ExistingID uint   `json:"existing_question_id"`
}

// AddQuestions adds questions to an existing source. Every question is
// validated first; if any breaks a rule nothing is saved. Questions already
// in the source (same id, or same text ignoring case and spacing) are skipped
// and reported, so sending the same batch twice adds nothing the second time.
// The rest are saved together in one transaction. With dryRun, nothing is
// saved and the result says what would happen.
func (s *Sources) AddQuestions(ctx context.Context, sourceID uint, items []QuestionInput, dryRun bool) (*AddQuestionsResult, error) {
	var res *AddQuestionsResult
	err := s.store.InTx(ctx, func(tx *store.Store) error {
		ds, err := tx.Sources.Get(ctx, sourceID)
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("source %w", ErrNotFound)
		}
		if err != nil {
			return err
		}
		if problems := ValidateQuestions(items); len(problems) > 0 {
			return invalidItems(problems)
		}
		res, err = addQuestions(ctx, tx, ds, items, dryRun)
		return err
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// addQuestions stores the items in ds that aren't already there, inside the
// caller's transaction, and updates the source's question count. The items
// must already be valid.
func addQuestions(ctx context.Context, tx *store.Store, ds *models.DataSource, items []QuestionInput, dryRun bool) (*AddQuestionsResult, error) {
	existing, err := tx.Questions.Keys(ctx, ds.ID)
	if err != nil {
		return nil, err
	}
	byID := map[string]uint{}
	byText := map[string]uint{}
	for _, k := range existing {
		if k.ExternalID != nil {
			byID[*k.ExternalID] = k.ID
		}
		byText[normalise(k.Content)] = k.ID
	}

	res := &AddQuestionsResult{DryRun: dryRun, Skipped: []SkippedQuestion{}}
	var toAdd []QuestionInput
	for i, it := range items {
		if id, ok := byID[it.ID]; ok && it.ID != "" {
			res.Skipped = append(res.Skipped, SkippedQuestion{Index: i, ID: it.ID, Reason: "a question with this id is already in the source", ExistingID: id})
			continue
		}
		if id, ok := byText[normalise(it.Question)]; ok {
			res.Skipped = append(res.Skipped, SkippedQuestion{Index: i, ID: it.ID, Reason: "a question with the same text is already in the source", ExistingID: id})
			continue
		}
		toAdd = append(toAdd, it)
	}
	res.Added = len(toAdd)
	res.QuestionCount = len(existing) + len(toAdd)
	if dryRun {
		return res, nil
	}

	for _, it := range toAdd {
		topic, err := findTopic(ctx, tx, it)
		if err != nil {
			return nil, fmt.Errorf("find topic: %w", err)
		}
		q := newQuestion(ds.ID, topic.ID, it)
		if err := tx.Questions.Create(ctx, q); err != nil {
			return nil, fmt.Errorf("create question: %w", err)
		}
		res.AddedIDs = append(res.AddedIDs, q.ID)
	}
	if res.QuestionCount, err = tx.Questions.Count(ctx, ds.ID); err != nil {
		return nil, err
	}
	ds.QuestionCount = res.QuestionCount
	if err := tx.Sources.Save(ctx, ds); err != nil {
		return nil, fmt.Errorf("save datasource: %w", err)
	}
	return res, nil
}

// findTopic returns the topic a validated input belongs to. The topic, and the
// one it sits under, are created the first time a question uses them. The one
// above is always looked up at the top level, which keeps topics two levels
// deep.
func findTopic(ctx context.Context, tx *store.Store, it QuestionInput) (*models.Topic, error) {
	var parent *models.Topic
	if name := strings.TrimSpace(it.ParentTopic); name != "" {
		var err error
		if parent, err = tx.Topics.FindOrCreate(ctx, nil, name); err != nil {
			return nil, err
		}
	}
	return tx.Topics.FindOrCreate(ctx, parent, strings.TrimSpace(it.Topic))
}

// newQuestion turns a validated input into a question with labelled choices.
func newQuestion(sourceID, topicID uint, it QuestionInput) *models.Question {
	q := &models.Question{
		DataSourceID: sourceID,
		Content:      it.Question,
		Explanation:  it.Explanation,
		TopicID:      &topicID,
		Type:         "mcq",
		Flagged:      it.Flagged,
	}
	if it.ID != "" {
		id := it.ID
		q.ExternalID = &id
	}
	for i, opt := range it.Options {
		q.Choices = append(q.Choices, models.Choice{Label: choiceLabels[i], Content: opt, IsCorrect: i == it.Correct})
	}
	return q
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
