package store

import (
	"context"
	"notable-llm/backend/models"

	"gorm.io/gorm"
)

// QuestionStore stores questions and their choices.
type QuestionStore struct{ db *gorm.DB }

// Create inserts a question and then its choices (q.Choices), setting each
// choice's QuestionID.
func (s *QuestionStore) Create(ctx context.Context, q *models.Question) error {
	choices := q.Choices
	q.Choices = nil
	defer func() { q.Choices = choices }()
	return s.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		if err := db.Create(q).Error; err != nil {
			return err
		}
		for i := range choices {
			choices[i].QuestionID = q.ID
			if err := db.Create(&choices[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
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

// Choice returns one answer choice.
func (s *QuestionStore) Choice(ctx context.Context, id uint) (*models.Choice, error) {
	var c models.Choice
	if err := first(ctx, s.db, &c, id); err != nil {
		return nil, err
	}
	return &c, nil
}

// PickFilter selects questions from one notebook for a quick quiz.
type PickFilter struct {
	FolderID    uint
	SourceIDs   []uint
	Topics      []string
	WrongOnly   bool   // answered wrong at least once
	FlaggedOnly bool   // flagged on import or in an attempt in this notebook
	Combinator  string // "or" joins WrongOnly and FlaggedOnly with OR; otherwise AND
	Limit       int    // > 0: at most this many
}

// Pick returns ids of matching questions: never-answered questions first,
// random order within the unanswered and answered groups.
func (s *QuestionStore) Pick(ctx context.Context, f PickFilter) ([]uint, error) {
	q := s.db.WithContext(ctx).Model(&models.Question{}).
		Joins("JOIN data_sources ds ON ds.id = questions.data_source_id").
		Where("ds.folder_id = ?", f.FolderID)
	if len(f.SourceIDs) > 0 {
		q = q.Where("questions.data_source_id IN ?", f.SourceIDs)
	}
	if len(f.Topics) > 0 {
		q = q.Where("questions.topic IN ?", f.Topics)
	}
	wrongSQL := `questions.id IN (
		SELECT DISTINCT r.question_id FROM responses r WHERE r.is_correct = 0
	)`
	flaggedSQL := `(questions.flagged = ? OR questions.id IN (
		SELECT DISTINCT fq.question_id FROM flagged_questions fq
		JOIN attempts a ON a.id = fq.attempt_id
		WHERE a.folder_id = ?
	))`
	switch {
	case f.WrongOnly && f.FlaggedOnly && f.Combinator == "or":
		q = q.Where("(("+wrongSQL+") OR "+flaggedSQL+")", true, f.FolderID)
	case f.WrongOnly && f.FlaggedOnly:
		q = q.Where(wrongSQL).Where(flaggedSQL, true, f.FolderID)
	case f.WrongOnly:
		q = q.Where(wrongSQL)
	case f.FlaggedOnly:
		q = q.Where(flaggedSQL, true, f.FolderID)
	}
	// Unanswered (NOT IN responses -> 0) sorts before answered (1); RANDOM()
	// shuffles within each group so the same unseen set isn't always first.
	q = q.Order(`(questions.id IN (SELECT DISTINCT question_id FROM responses)) ASC`).
		Order("RANDOM()")
	if f.Limit > 0 {
		q = q.Limit(f.Limit)
	}
	var ids []uint
	err := q.Pluck("questions.id", &ids).Error
	return ids, err
}

// QuestionKey identifies an existing question for duplicate checks.
type QuestionKey struct {
	ID         uint
	ExternalID *string
	Content    string
}

// Keys returns the id, external id and text of every question in a source.
func (s *QuestionStore) Keys(ctx context.Context, sourceID uint) ([]QuestionKey, error) {
	var out []QuestionKey
	err := s.db.WithContext(ctx).Model(&models.Question{}).Select("id", "external_id", "content").
		Where("data_source_id = ?", sourceID).Scan(&out).Error
	return out, err
}

// Count returns how many questions a source has.
func (s *QuestionStore) Count(ctx context.Context, sourceID uint) (int, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&models.Question{}).Where("data_source_id = ?", sourceID).Count(&n).Error
	return int(n), err
}

// TopicCount is how many questions in a source have a topic.
type TopicCount struct {
	SourceID uint
	Topic    string
	Count    int
}

// TopicCounts returns the number of questions per topic in every source,
// biggest topics first within a source.
func (s *QuestionStore) TopicCounts(ctx context.Context) ([]TopicCount, error) {
	var out []TopicCount
	err := s.db.WithContext(ctx).Model(&models.Question{}).
		Select("data_source_id AS source_id, topic, COUNT(*) AS count").
		Where("topic != ''").
		Group("data_source_id, topic").
		Order("data_source_id, count DESC, topic").
		Scan(&out).Error
	return out, err
}
