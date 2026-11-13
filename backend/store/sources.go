package store

import (
	"context"
	"quiz-app/backend/models"

	"gorm.io/gorm"
)

// SourceStore stores sources (question banks) together with their questions
// and choices, which never exist without a source.
type SourceStore struct{ db *gorm.DB }

// IDsInFolders returns the ids of every source in the given notebooks.
func (s *SourceStore) IDsInFolders(ctx context.Context, folderIDs []uint) ([]uint, error) {
	var ids []uint
	err := s.db.WithContext(ctx).Model(&models.DataSource{}).Where("folder_id IN ?", folderIDs).Pluck("id", &ids).Error
	return ids, err
}

// DeleteWithQuestions removes the given sources, their questions, the
// questions' choices and any flags on those questions.
func (s *SourceStore) DeleteWithQuestions(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	db := s.db.WithContext(ctx)
	var qIDs []uint
	if err := db.Model(&models.Question{}).Where("data_source_id IN ?", ids).Pluck("id", &qIDs).Error; err != nil {
		return err
	}
	if len(qIDs) > 0 {
		if err := db.Where("question_id IN ?", qIDs).Delete(&models.FlaggedQuestion{}).Error; err != nil {
			return err
		}
		if err := db.Where("question_id IN ?", qIDs).Delete(&models.Choice{}).Error; err != nil {
			return err
		}
	}
	if err := db.Where("data_source_id IN ?", ids).Delete(&models.Question{}).Error; err != nil {
		return err
	}
	return db.Where("id IN ?", ids).Delete(&models.DataSource{}).Error
}

// IDsInGroups returns the ids of the sources placed directly in the given
// groups.
func (s *SourceStore) IDsInGroups(ctx context.Context, groupIDs []uint) ([]uint, error) {
	var ids []uint
	err := s.db.WithContext(ctx).Model(&models.DataSource{}).Where("data_source_folder_id IN ?", groupIDs).Pluck("id", &ids).Error
	return ids, err
}
