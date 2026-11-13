package services

import (
	"context"
	"errors"
	"fmt"
	"quiz-app/backend/models"
	"quiz-app/backend/store"
	"slices"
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

// UpdateGroupInput changes the fields that are non-nil. ClearParent moves the
// group to the top level of its notebook and wins over ParentID.
type UpdateGroupInput struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	ParentID    *uint   `json:"parent_id"`
	ClearParent bool    `json:"clear_parent"`
}

func (g *Groups) Update(ctx context.Context, id uint, in UpdateGroupInput) (*models.DataSourceFolder, error) {
	grp, err := g.store.Groups.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.Name != nil {
		grp.Name = *in.Name
	}
	if in.Description != nil {
		grp.Description = *in.Description
	}
	if in.ClearParent {
		grp.ParentID = nil
	} else if in.ParentID != nil {
		if *in.ParentID == grp.ID {
			return nil, invalid("folder cannot be its own parent")
		}
		if err := g.checkParent(ctx, grp.FolderID, *in.ParentID, "invalid parent"); err != nil {
			return nil, err
		}
		ancestors, err := g.store.Groups.AncestorIDs(ctx, *in.ParentID)
		if err != nil {
			return nil, err
		}
		if slices.Contains(ancestors, grp.ID) {
			return nil, invalid("move would create a cycle")
		}
		grp.ParentID = in.ParentID
	}
	if err := g.store.Groups.Save(ctx, grp); err != nil {
		return nil, fmt.Errorf("save group: %w", err)
	}
	return grp, nil
}

// Delete removes a group. A group that contains other groups or sources is
// only deleted when cascade is true, and then everything inside goes too.
func (g *Groups) Delete(ctx context.Context, id uint, cascade bool) error {
	s := g.store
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
}

// checkParent fails with msg unless parentID is a group in notebookID.
func (g *Groups) checkParent(ctx context.Context, notebookID, parentID uint, msg string) error {
	parent, err := g.store.Groups.Get(ctx, parentID)
	if errors.Is(err, ErrNotFound) || (err == nil && parent.FolderID != notebookID) {
		return invalid("%s", msg)
	}
	return err
}
