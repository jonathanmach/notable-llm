package store

import (
	"context"
	"notable-llm/backend/models"

	"gorm.io/gorm"
)

// FolderStore stores notebooks (the folders table).
type FolderStore struct{ db *gorm.DB }

// List returns every notebook, newest first.
func (s *FolderStore) List(ctx context.Context) ([]models.Folder, error) {
	var out []models.Folder
	err := s.db.WithContext(ctx).Order("created_at desc").Find(&out).Error
	return out, err
}

func (s *FolderStore) Get(ctx context.Context, id uint) (*models.Folder, error) {
	var f models.Folder
	if err := first(ctx, s.db, &f, id); err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *FolderStore) Create(ctx context.Context, f *models.Folder) error {
	return s.db.WithContext(ctx).Create(f).Error
}

// Save writes every column of f.
func (s *FolderStore) Save(ctx context.Context, f *models.Folder) error {
	return s.db.WithContext(ctx).Save(f).Error
}

// SubtreeIDs returns id and the ids of all notebooks nested under it.
func (s *FolderStore) SubtreeIDs(ctx context.Context, id uint) ([]uint, error) {
	return subtreeIDs(ctx, s.db, &models.Folder{}, id)
}

// AncestorIDs returns the parent chain above id, nearest first.
func (s *FolderStore) AncestorIDs(ctx context.Context, id uint) ([]uint, error) {
	return ancestorIDs(ctx, s.db, &models.Folder{}, id)
}

// Delete removes the given notebooks only (not their contents).
func (s *FolderStore) Delete(ctx context.Context, ids []uint) error {
	return s.db.WithContext(ctx).Where("id IN ?", ids).Delete(&models.Folder{}).Error
}
