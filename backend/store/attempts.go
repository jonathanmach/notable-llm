package store

import (
	"context"
	"errors"
	"quiz-app/backend/models"

	"gorm.io/gorm"
)

// AttemptStore stores attempts (play-throughs) with their question order,
// responses and flags.
type AttemptStore struct{ db *gorm.DB }

// IDsInFolders returns the ids of every attempt in the given notebooks.
func (s *AttemptStore) IDsInFolders(ctx context.Context, folderIDs []uint) ([]uint, error) {
	var ids []uint
	err := s.db.WithContext(ctx).Model(&models.Attempt{}).Where("folder_id IN ?", folderIDs).Pluck("id", &ids).Error
	return ids, err
}

// Delete removes the given attempts with their responses, question order and
// flags.
func (s *AttemptStore) Delete(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	return s.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		for _, m := range []any{&models.Response{}, &models.AttemptQ{}, &models.FlaggedQuestion{}} {
			if err := db.Where("attempt_id IN ?", ids).Delete(m).Error; err != nil {
				return err
			}
		}
		return db.Where("id IN ?", ids).Delete(&models.Attempt{}).Error
	})
}

// LastCompletedForQuiz returns the most recently completed attempt of a saved
// quiz, or ErrNotFound if it was never completed.
func (s *AttemptStore) LastCompletedForQuiz(ctx context.Context, quizID uint) (*models.Attempt, error) {
	var a models.Attempt
	err := s.db.WithContext(ctx).Where("quiz_id = ? AND completed_at IS NOT NULL", quizID).
		Order("completed_at desc").First(&a).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *AttemptStore) Get(ctx context.Context, id uint) (*models.Attempt, error) {
	var a models.Attempt
	if err := first(ctx, s.db, &a, id); err != nil {
		return nil, err
	}
	return &a, nil
}

// Create inserts an attempt and its question order.
func (s *AttemptStore) Create(ctx context.Context, a *models.Attempt, questionIDs []uint) error {
	return s.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		if err := db.Create(a).Error; err != nil {
			return err
		}
		for i, qid := range questionIDs {
			if err := db.Create(&models.AttemptQ{AttemptID: a.ID, QuestionID: qid, Position: i}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *AttemptStore) Save(ctx context.Context, a *models.Attempt) error {
	return s.db.WithContext(ctx).Save(a).Error
}

// QuestionIDs returns an attempt's question ids in play order.
func (s *AttemptStore) QuestionIDs(ctx context.Context, attemptID uint) ([]uint, error) {
	var ids []uint
	err := s.db.WithContext(ctx).Model(&models.AttemptQ{}).Where("attempt_id = ?", attemptID).Order("position").Pluck("question_id", &ids).Error
	return ids, err
}

// ListActive returns a notebook's unfinished attempts, newest first.
func (s *AttemptStore) ListActive(ctx context.Context, folderID uint) ([]models.Attempt, error) {
	var out []models.Attempt
	err := s.db.WithContext(ctx).Where("folder_id = ? AND completed_at IS NULL", folderID).Order("started_at desc").Find(&out).Error
	return out, err
}

// ListCompleted returns a notebook's finished attempts, oldest first.
func (s *AttemptStore) ListCompleted(ctx context.Context, folderID uint) ([]models.Attempt, error) {
	var out []models.Attempt
	err := s.db.WithContext(ctx).Where("folder_id = ? AND completed_at IS NOT NULL", folderID).Order("completed_at asc").Find(&out).Error
	return out, err
}

func (s *AttemptStore) Responses(ctx context.Context, attemptID uint) ([]models.Response, error) {
	var out []models.Response
	err := s.db.WithContext(ctx).Where("attempt_id = ?", attemptID).Find(&out).Error
	return out, err
}

// CountResponses counts an attempt's answers; correctOnly counts right ones.
func (s *AttemptStore) CountResponses(ctx context.Context, attemptID uint, correctOnly bool) (int, error) {
	tx := s.db.WithContext(ctx).Model(&models.Response{}).Where("attempt_id = ?", attemptID)
	if correctOnly {
		tx = tx.Where("is_correct = 1")
	}
	var n int64
	err := tx.Count(&n).Error
	return int(n), err
}

// FindResponse returns the answer to a question in an attempt, or ErrNotFound.
func (s *AttemptStore) FindResponse(ctx context.Context, attemptID, questionID uint) (*models.Response, error) {
	var r models.Response
	err := s.db.WithContext(ctx).Where("attempt_id = ? AND question_id = ?", attemptID, questionID).First(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *AttemptStore) CreateResponse(ctx context.Context, r *models.Response) error {
	return s.db.WithContext(ctx).Create(r).Error
}

func (s *AttemptStore) Flags(ctx context.Context, attemptID uint) ([]models.FlaggedQuestion, error) {
	var out []models.FlaggedQuestion
	err := s.db.WithContext(ctx).Where("attempt_id = ?", attemptID).Find(&out).Error
	return out, err
}

// Flag flags a question in an attempt, returning the existing flag if there
// is one.
func (s *AttemptStore) Flag(ctx context.Context, attemptID, questionID uint) (*models.FlaggedQuestion, error) {
	f := models.FlaggedQuestion{AttemptID: attemptID, QuestionID: questionID}
	err := s.db.WithContext(ctx).Where(models.FlaggedQuestion{AttemptID: attemptID, QuestionID: questionID}).FirstOrCreate(&f).Error
	return &f, err
}

func (s *AttemptStore) Unflag(ctx context.Context, attemptID, questionID uint) error {
	return s.db.WithContext(ctx).Where("attempt_id = ? AND question_id = ?", attemptID, questionID).Delete(&models.FlaggedQuestion{}).Error
}
