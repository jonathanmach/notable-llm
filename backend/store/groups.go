package store

import (
	"context"
	"quiz-app/backend/models"

	"gorm.io/gorm"
)

// GroupStore stores the groups that organise sources inside a notebook (the
// data_source_folders table).
type GroupStore struct{ db *gorm.DB }

// DeleteInFolders removes every group belonging to the given notebooks.
func (s *GroupStore) DeleteInFolders(ctx context.Context, folderIDs []uint) error {
	return s.db.WithContext(ctx).Where("folder_id IN ?", folderIDs).Delete(&models.DataSourceFolder{}).Error
}
