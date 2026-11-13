package services

import (
	"context"
	"fmt"
	"quiz-app/backend/models"
	"quiz-app/backend/opt"
	"quiz-app/backend/store"
	"slices"
)

// Notebooks manages notebooks (models.Folder): nested containers for groups,
// sources, quizzes and attempts.
type Notebooks struct {
	store *store.Store
}

func NewNotebooks(s *store.Store) *Notebooks { return &Notebooks{store: s} }

func (n *Notebooks) List(ctx context.Context) ([]models.Folder, error) {
	return n.store.Folders.List(ctx)
}

type CreateNotebookInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Color       string `json:"color"`
	ParentID    *uint  `json:"parent_id"`
}

func (n *Notebooks) Create(ctx context.Context, in CreateNotebookInput) (*models.Folder, error) {
	f := &models.Folder{Name: in.Name, Description: in.Description, Color: in.Color, ParentID: in.ParentID}
	if err := n.store.Folders.Create(ctx, f); err != nil {
		return nil, fmt.Errorf("create notebook: %w", err)
	}
	return f, nil
}

// UpdateNotebookInput changes only the fields that are Set. ParentID set to
// nil moves the notebook to the top level.
type UpdateNotebookInput struct {
	Name        opt.Field[string] `json:"name"`
	Description opt.Field[string] `json:"description"`
	Color       opt.Field[string] `json:"color"`
	ParentID    opt.Field[*uint]  `json:"parent_id"`
}

func (n *Notebooks) Update(ctx context.Context, id uint, in UpdateNotebookInput) (*models.Folder, error) {
	f, err := n.store.Folders.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.Name.Set {
		f.Name = in.Name.Value
	}
	if in.Description.Set {
		f.Description = in.Description.Value
	}
	if in.Color.Set {
		f.Color = in.Color.Value
	}
	if in.ParentID.Set {
		f.ParentID = in.ParentID.Value
	}
	if f.ParentID != nil {
		if *f.ParentID == f.ID {
			return nil, invalid("folder cannot be its own parent")
		}
		ancestors, err := n.store.Folders.AncestorIDs(ctx, *f.ParentID)
		if err != nil {
			return nil, err
		}
		if slices.Contains(ancestors, f.ID) {
			return nil, invalid("move would create a cycle")
		}
	}
	if err := n.store.Folders.Save(ctx, f); err != nil {
		return nil, fmt.Errorf("save notebook: %w", err)
	}
	return f, nil
}

// Delete removes a notebook, every notebook nested in it, and everything they
// contain: groups, sources with their questions, quizzes and attempts.
func (n *Notebooks) Delete(ctx context.Context, id uint) error {
	s := n.store
	folderIDs, err := s.Folders.SubtreeIDs(ctx, id)
	if err != nil {
		return err
	}
	sourceIDs, err := s.Sources.IDsInFolders(ctx, folderIDs)
	if err != nil {
		return err
	}
	if err := s.Sources.DeleteWithQuestions(ctx, sourceIDs); err != nil {
		return err
	}
	quizIDs, err := s.Quizzes.IDsInFolders(ctx, folderIDs)
	if err != nil {
		return err
	}
	if err := s.Quizzes.Delete(ctx, quizIDs); err != nil {
		return err
	}
	attemptIDs, err := s.Attempts.IDsInFolders(ctx, folderIDs)
	if err != nil {
		return err
	}
	if err := s.Attempts.Delete(ctx, attemptIDs); err != nil {
		return err
	}
	if err := s.Groups.DeleteInFolders(ctx, folderIDs); err != nil {
		return err
	}
	return s.Folders.Delete(ctx, folderIDs)
}
