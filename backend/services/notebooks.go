package services

import (
	"context"
	"errors"
	"fmt"
	"quiz-app/backend/models"
	"quiz-app/backend/opt"
	"quiz-app/backend/store"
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
	if in.ParentID.Set && in.ParentID.Value != nil {
		parentID := *in.ParentID.Value
		if _, err := n.store.Folders.Get(ctx, parentID); errors.Is(err, ErrNotFound) {
			return nil, invalid("invalid parent")
		} else if err != nil {
			return nil, err
		}
		if err := checkMove(ctx, f.ID, parentID, n.store.Folders.AncestorIDs); err != nil {
			return nil, err
		}
	}
	in.Name.Apply(&f.Name)
	in.Description.Apply(&f.Description)
	in.Color.Apply(&f.Color)
	in.ParentID.Apply(&f.ParentID)
	if err := n.store.Folders.Save(ctx, f); err != nil {
		return nil, fmt.Errorf("save notebook: %w", err)
	}
	return f, nil
}

// Delete removes a notebook, every notebook nested in it, and everything they
// contain: groups, sources with their questions, quizzes and attempts.
func (n *Notebooks) Delete(ctx context.Context, id uint) error {
	return n.store.InTx(ctx, func(s *store.Store) error {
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
	})
}
