package store

import (
	"context"
	"quiz-app/backend/models"

	"gorm.io/gorm"
)

// QuizStore stores saved quizzes and their ordered question lists.
type QuizStore struct{ db *gorm.DB }

// List returns a notebook's saved quizzes, newest first.
func (s *QuizStore) List(ctx context.Context, folderID uint) ([]models.Quiz, error) {
	var out []models.Quiz
	err := s.db.WithContext(ctx).Where("folder_id = ?", folderID).Order("created_at desc").Find(&out).Error
	return out, err
}

func (s *QuizStore) Get(ctx context.Context, id uint) (*models.Quiz, error) {
	var q models.Quiz
	if err := first(ctx, s.db, &q, id); err != nil {
		return nil, err
	}
	return &q, nil
}

// Create inserts quiz and links questionIDs to it in the given order.
func (s *QuizStore) Create(ctx context.Context, quiz *models.Quiz, questionIDs []uint) error {
	return s.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		if err := db.Create(quiz).Error; err != nil {
			return err
		}
		for i, qid := range questionIDs {
			if err := db.Create(&models.QuizQuestion{QuizID: quiz.ID, QuestionID: qid, Position: i}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// QuestionIDs returns a quiz's question ids in quiz order.
func (s *QuizStore) QuestionIDs(ctx context.Context, quizID uint) ([]uint, error) {
	var ids []uint
	err := s.db.WithContext(ctx).Model(&models.QuizQuestion{}).Where("quiz_id = ?", quizID).Order("position").Pluck("question_id", &ids).Error
	return ids, err
}

func (s *QuizStore) QuestionCount(ctx context.Context, quizID uint) (int, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&models.QuizQuestion{}).Where("quiz_id = ?", quizID).Count(&n).Error
	return int(n), err
}

// IDsInFolders returns the ids of every saved quiz in the given notebooks.
func (s *QuizStore) IDsInFolders(ctx context.Context, folderIDs []uint) ([]uint, error) {
	var ids []uint
	err := s.db.WithContext(ctx).Model(&models.Quiz{}).Where("folder_id IN ?", folderIDs).Pluck("id", &ids).Error
	return ids, err
}

// Delete removes the given quizzes and their question lists.
func (s *QuizStore) Delete(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	return s.db.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		if err := db.Where("quiz_id IN ?", ids).Delete(&models.QuizQuestion{}).Error; err != nil {
			return err
		}
		return db.Where("id IN ?", ids).Delete(&models.Quiz{}).Error
	})
}
