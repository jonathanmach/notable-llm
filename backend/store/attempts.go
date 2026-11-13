package store

import (
	"context"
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
	db := s.db.WithContext(ctx)
	for _, m := range []any{&models.Response{}, &models.AttemptQ{}, &models.FlaggedQuestion{}} {
		if err := db.Where("attempt_id IN ?", ids).Delete(m).Error; err != nil {
			return err
		}
	}
	return db.Where("id IN ?", ids).Delete(&models.Attempt{}).Error
}
