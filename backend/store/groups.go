package store

import (
	"context"
	"notable-llm/backend/models"

	"gorm.io/gorm"
)

// GroupStore stores the groups that organise sources inside a notebook (the
// data_source_folders table).
type GroupStore struct{ db *gorm.DB }

// List returns a notebook's groups in creation order.
func (s *GroupStore) List(ctx context.Context, folderID uint) ([]models.DataSourceFolder, error) {
	var out []models.DataSourceFolder
	err := s.db.WithContext(ctx).Where("folder_id = ?", folderID).Order("id asc").Find(&out).Error
	return out, err
}

func (s *GroupStore) Get(ctx context.Context, id uint) (*models.DataSourceFolder, error) {
	var g models.DataSourceFolder
	if err := first(ctx, s.db, &g, id); err != nil {
		return nil, err
	}
	return &g, nil
}

func (s *GroupStore) Create(ctx context.Context, g *models.DataSourceFolder) error {
	return s.db.WithContext(ctx).Create(g).Error
}

func (s *GroupStore) Save(ctx context.Context, g *models.DataSourceFolder) error {
	return s.db.WithContext(ctx).Save(g).Error
}

// SubtreeIDs returns id and the ids of all groups nested under it.
func (s *GroupStore) SubtreeIDs(ctx context.Context, id uint) ([]uint, error) {
	return subtreeIDs(ctx, s.db, &models.DataSourceFolder{}, id)
}

// AncestorIDs returns the parent chain above id, nearest first.
func (s *GroupStore) AncestorIDs(ctx context.Context, id uint) ([]uint, error) {
	return ancestorIDs(ctx, s.db, &models.DataSourceFolder{}, id)
}

// SourceIDsUnder returns the ids of every source inside the given groups or
// any group nested in them.
func (s *GroupStore) SourceIDsUnder(ctx context.Context, groupIDs []uint) ([]uint, error) {
	if len(groupIDs) == 0 {
		return nil, nil
	}
	all := append([]uint{}, groupIDs...)
	frontier := groupIDs
	for i := 0; len(frontier) > 0 && i < maxTreeDepth; i++ {
		var next []uint
		if err := s.db.WithContext(ctx).Model(&models.DataSourceFolder{}).Where("parent_id IN ?", frontier).Pluck("id", &next).Error; err != nil {
			return nil, err
		}
		all = append(all, next...)
		frontier = next
	}
	var ids []uint
	err := s.db.WithContext(ctx).Model(&models.DataSource{}).Where("data_source_folder_id IN ?", all).Pluck("id", &ids).Error
	return ids, err
}

// Delete removes the given groups only (not their sources).
func (s *GroupStore) Delete(ctx context.Context, ids []uint) error {
	return s.db.WithContext(ctx).Where("id IN ?", ids).Delete(&models.DataSourceFolder{}).Error
}

// DeleteInFolders removes every group belonging to the given notebooks.
func (s *GroupStore) DeleteInFolders(ctx context.Context, folderIDs []uint) error {
	return s.db.WithContext(ctx).Where("folder_id IN ?", folderIDs).Delete(&models.DataSourceFolder{}).Error
}

// ListAll returns every group in every notebook.
func (s *GroupStore) ListAll(ctx context.Context) ([]models.DataSourceFolder, error) {
	var out []models.DataSourceFolder
	err := s.db.WithContext(ctx).Order("id").Find(&out).Error
	return out, err
}
