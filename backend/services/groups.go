package services

import (
	"context"
	"errors"
	"fmt"
	"notable-llm/backend/models"
	"notable-llm/backend/opt"
	"notable-llm/backend/store"
	"time"
)

// Groups manages groups (models.DataSourceFolder): nested containers that
// organise sources inside one notebook.
type Groups struct {
	store *store.Store
}

func NewGroups(s *store.Store) *Groups { return &Groups{store: s} }

func (g *Groups) List(ctx context.Context, notebookID uint) ([]models.DataSourceFolder, error) {
	return g.store.Groups.List(ctx, notebookID)
}

func (g *Groups) Get(ctx context.Context, id uint) (*models.DataSourceFolder, error) {
	return g.store.Groups.Get(ctx, id)
}

type CreateGroupInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ParentID    *uint  `json:"parent_id"`
}

func (g *Groups) Create(ctx context.Context, notebookID uint, in CreateGroupInput) (*models.DataSourceFolder, error) {
	if in.ParentID != nil {
		if err := g.checkParent(ctx, notebookID, *in.ParentID, "invalid parent"); err != nil {
			return nil, err
		}
	}
	grp := &models.DataSourceFolder{
		FolderID:    notebookID,
		ParentID:    in.ParentID,
		Name:        in.Name,
		Description: in.Description,
		CreatedAt:   time.Now(),
	}
	if err := g.store.Groups.Create(ctx, grp); err != nil {
		return nil, fmt.Errorf("create group: %w", err)
	}
	return grp, nil
}

// UpdateGroupInput changes only the fields that are Set. ParentID set to nil
// moves the group to the top level of its notebook.
type UpdateGroupInput struct {
	Name        opt.Field[string] `json:"name"`
	Description opt.Field[string] `json:"description"`
	ParentID    opt.Field[*uint]  `json:"parent_id"`
}

func (g *Groups) Update(ctx context.Context, id uint, in UpdateGroupInput) (*models.DataSourceFolder, error) {
	grp, err := g.store.Groups.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.ParentID.Set && in.ParentID.Value != nil {
		parentID := *in.ParentID.Value
		if err := g.checkParent(ctx, grp.FolderID, parentID, "invalid parent"); err != nil {
			return nil, err
		}
		if err := checkMove(ctx, grp.ID, parentID, g.store.Groups.AncestorIDs); err != nil {
			return nil, err
		}
	}
	in.Name.Apply(&grp.Name)
	in.Description.Apply(&grp.Description)
	in.ParentID.Apply(&grp.ParentID)
	if err := g.store.Groups.Save(ctx, grp); err != nil {
		return nil, fmt.Errorf("save group: %w", err)
	}
	return grp, nil
}

// Delete removes a group. A group that contains other groups or sources is
// only deleted when cascade is true, and then everything inside goes too.
func (g *Groups) Delete(ctx context.Context, id uint, cascade bool) error {
	return g.store.InTx(ctx, func(s *store.Store) error {
		if _, err := s.Groups.Get(ctx, id); err != nil {
			return err
		}
		subtree, err := s.Groups.SubtreeIDs(ctx, id)
		if err != nil {
			return err
		}
		sourceIDs, err := s.Sources.IDsInGroups(ctx, subtree)
		if err != nil {
			return err
		}
		childGroups := len(subtree) - 1
		if !cascade && (childGroups > 0 || len(sourceIDs) > 0) {
			return &ConflictError{
				Message: "folder not empty",
				Details: map[string]any{"child_folder_count": childGroups, "datasource_count": len(sourceIDs)},
			}
		}
		if err := s.Sources.DeleteWithQuestions(ctx, sourceIDs); err != nil {
			return err
		}
		return s.Groups.Delete(ctx, subtree)
	})
}

// checkParent fails with msg unless parentID is a group in notebookID.
func (g *Groups) checkParent(ctx context.Context, notebookID, parentID uint, msg string) error {
	parent, err := g.store.Groups.Get(ctx, parentID)
	if errors.Is(err, ErrNotFound) || (err == nil && parent.FolderID != notebookID) {
		return invalid("%s", msg)
	}
	return err
}
