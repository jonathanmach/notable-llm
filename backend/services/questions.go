package services

import (
	"context"
	"notable-llm/backend/models"
	"notable-llm/backend/store"
)

// Questions searches the question bank across sources.
type Questions struct {
	store *store.Store
}

func NewQuestions(s *store.Store) *Questions { return &Questions{store: s} }

// QuestionQuery selects questions. Empty fields don't filter.
type QuestionQuery struct {
	SourceIDs   []uint
	GroupIDs    []uint // adds every source inside these groups (and nested groups)
	NotebookID  *uint
	Topics      []string
	WrongOnly   bool
	FlaggedOnly bool
	Combinator  string // "or" or "and" (default) between WrongOnly and FlaggedOnly
	Limit       int    // > 0: this many, randomly chosen
}

func (q *Questions) List(ctx context.Context, in QuestionQuery) ([]models.Question, error) {
	sourceIDs, err := q.withGroups(ctx, in.SourceIDs, in.GroupIDs)
	if err != nil {
		return nil, err
	}
	combinator := in.Combinator
	if combinator != "or" {
		combinator = "and"
	}
	return q.store.Questions.Search(ctx, store.QuestionFilter{
		SourceIDs:   sourceIDs,
		FolderID:    in.NotebookID,
		Topics:      in.Topics,
		WrongOnly:   in.WrongOnly,
		FlaggedOnly: in.FlaggedOnly,
		Combinator:  combinator,
		Limit:       in.Limit,
	})
}

// Topics returns the distinct topics in the given sources and groups, or in
// every source when both are empty.
func (q *Questions) Topics(ctx context.Context, sourceIDs, groupIDs []uint) ([]string, error) {
	ids, err := q.withGroups(ctx, sourceIDs, groupIDs)
	if err != nil {
		return nil, err
	}
	return q.store.Questions.Topics(ctx, ids)
}

// withGroups adds the sources inside groupIDs to sourceIDs.
func (q *Questions) withGroups(ctx context.Context, sourceIDs, groupIDs []uint) ([]uint, error) {
	inGroups, err := q.store.Groups.SourceIDsUnder(ctx, groupIDs)
	if err != nil {
		return nil, err
	}
	return append(sourceIDs, inGroups...), nil
}
