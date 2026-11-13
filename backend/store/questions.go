package store

import (
	"context"
	"quiz-app/backend/models"

	"gorm.io/gorm"
)

// QuestionStore stores questions and their choices.
type QuestionStore struct{ db *gorm.DB }

// Create inserts a question and then its choices (q.Choices), setting each
// choice's QuestionID.
func (s *QuestionStore) Create(ctx context.Context, q *models.Question) error {
	db := s.db.WithContext(ctx)
	choices := q.Choices
	q.Choices = nil
	if err := db.Create(q).Error; err != nil {
		return err
	}
	for i := range choices {
		choices[i].QuestionID = q.ID
		if err := db.Create(&choices[i]).Error; err != nil {
			return err
		}
	}
	q.Choices = choices
	return nil
}

// QuestionFilter selects questions. Empty fields don't filter.
type QuestionFilter struct {
	SourceIDs   []uint
	FolderID    *uint // only questions from this notebook's sources
	Topics      []string
	WrongOnly   bool   // answered wrong at least once and never right
	FlaggedOnly bool   // flagged on import or flagged in an attempt
	Combinator  string // "or" joins WrongOnly and FlaggedOnly with OR; otherwise AND
	Limit       int    // > 0: return this many, in random order
}

// Search returns the questions matching f, with their choices.
func (s *QuestionStore) Search(ctx context.Context, f QuestionFilter) ([]models.Question, error) {
	tx := s.db.WithContext(ctx).Preload("Choices")
	if len(f.SourceIDs) > 0 {
		tx = tx.Where("data_source_id IN ?", f.SourceIDs)
	}
	if f.FolderID != nil {
		tx = tx.Where(`data_source_id IN (SELECT id FROM data_sources WHERE folder_id = ?)`, *f.FolderID)
	}
	if len(f.Topics) > 0 {
		tx = tx.Where("topic IN ?", f.Topics)
	}
	wrongSQL := `id IN (
		SELECT question_id FROM responses WHERE is_correct = 0
	) AND id NOT IN (
		SELECT question_id FROM responses WHERE is_correct = 1
	)`
	flaggedSQL := `(flagged = ? OR id IN (SELECT DISTINCT question_id FROM flagged_questions))`
	flaggedArgs := []any{true}
	if f.FolderID != nil {
		flaggedSQL = `(flagged = ? OR id IN (
			SELECT DISTINCT fq.question_id FROM flagged_questions fq
			JOIN attempts a ON a.id = fq.attempt_id
			WHERE a.folder_id = ?
		))`
		flaggedArgs = []any{true, *f.FolderID}
	}
	switch {
	case f.WrongOnly && f.FlaggedOnly && f.Combinator == "or":
		tx = tx.Where("(("+wrongSQL+") OR "+flaggedSQL+")", flaggedArgs...)
	case f.WrongOnly && f.FlaggedOnly:
		tx = tx.Where(wrongSQL).Where(flaggedSQL, flaggedArgs...)
	case f.WrongOnly:
		tx = tx.Where(wrongSQL)
	case f.FlaggedOnly:
		tx = tx.Where(flaggedSQL, flaggedArgs...)
	}
	if f.Limit > 0 {
		tx = tx.Order("RANDOM()").Limit(f.Limit)
	}
	var out []models.Question
	err := tx.Find(&out).Error
	return out, err
}

// Topics returns the distinct non-empty topics, optionally only from the
// given sources.
func (s *QuestionStore) Topics(ctx context.Context, sourceIDs []uint) ([]string, error) {
	var topics []string
	tx := s.db.WithContext(ctx).Model(&models.Question{}).Distinct("topic").Where("topic != ''")
	if len(sourceIDs) > 0 {
		tx = tx.Where("data_source_id IN ?", sourceIDs)
	}
	err := tx.Pluck("topic", &topics).Error
	return topics, err
}

// WithChoices loads the given questions with their choices, in no particular
// order. Ids that don't exist are skipped.
func (s *QuestionStore) WithChoices(ctx context.Context, ids []uint) ([]models.Question, error) {
	var out []models.Question
	err := s.db.WithContext(ctx).Preload("Choices").Where("id IN ?", ids).Find(&out).Error
	return out, err
}
