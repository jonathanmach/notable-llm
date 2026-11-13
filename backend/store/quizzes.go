package store

import (
	"context"
	"quiz-app/backend/models"

	"gorm.io/gorm"
)

// QuizStore stores saved quizzes and their ordered question lists.
type QuizStore struct{ db *gorm.DB }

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
	db := s.db.WithContext(ctx)
	if err := db.Where("quiz_id IN ?", ids).Delete(&models.QuizQuestion{}).Error; err != nil {
		return err
	}
	return db.Where("id IN ?", ids).Delete(&models.Quiz{}).Error
}
