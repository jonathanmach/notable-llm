package services

import (
	"context"
	"errors"
	"fmt"
	"quiz-app/backend/models"
	"quiz-app/backend/store"
)

// Quizzes manages saved quizzes: named, ordered question lists in a notebook.
type Quizzes struct {
	store *store.Store
}

func NewQuizzes(s *store.Store) *Quizzes { return &Quizzes{store: s} }

// QuizSummary is a saved quiz with its size and latest completed score.
type QuizSummary struct {
	models.Quiz
	QuestionCount int  `json:"question_count"`
	LastScore     *int `json:"last_score"`
	LastTotal     *int `json:"last_total"`
}

func (q *Quizzes) List(ctx context.Context, notebookID uint) ([]QuizSummary, error) {
	quizzes, err := q.store.Quizzes.List(ctx, notebookID)
	if err != nil {
		return nil, err
	}
	out := make([]QuizSummary, 0, len(quizzes))
	for _, quiz := range quizzes {
		count, err := q.store.Quizzes.QuestionCount(ctx, quiz.ID)
		if err != nil {
			return nil, err
		}
		sum := QuizSummary{Quiz: quiz, QuestionCount: count}
		last, err := q.store.Attempts.LastCompletedForQuiz(ctx, quiz.ID)
		switch {
		case err == nil:
			sum.LastScore, sum.LastTotal = &last.Score, &last.Total
		case !errors.Is(err, ErrNotFound):
			return nil, err
		}
		out = append(out, sum)
	}
	return out, nil
}

type CreateQuizInput struct {
	Name        string `json:"name"`
	Mode        string `json:"mode"`
	QuestionIDs []uint `json:"question_ids"`
}

func (q *Quizzes) Create(ctx context.Context, notebookID uint, in CreateQuizInput) (*models.Quiz, error) {
	quiz := &models.Quiz{FolderID: notebookID, Name: in.Name, Mode: in.Mode}
	if err := q.store.Quizzes.Create(ctx, quiz, in.QuestionIDs); err != nil {
		return nil, fmt.Errorf("create quiz: %w", err)
	}
	return quiz, nil
}

// QuizDetail is a saved quiz with its questions in quiz order.
type QuizDetail struct {
	Quiz      models.Quiz       `json:"quiz"`
	Questions []models.Question `json:"questions"`
}

func (q *Quizzes) Get(ctx context.Context, id uint) (*QuizDetail, error) {
	quiz, err := q.store.Quizzes.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	ids, err := q.store.Quizzes.QuestionIDs(ctx, id)
	if err != nil {
		return nil, err
	}
	questions, err := loadOrdered(ctx, q.store, ids)
	if err != nil {
		return nil, err
	}
	return &QuizDetail{Quiz: *quiz, Questions: questions}, nil
}

// Delete removes a saved quiz. Its attempts are kept. Deleting a missing quiz
// is not an error.
func (q *Quizzes) Delete(ctx context.Context, id uint) error {
	return q.store.Quizzes.Delete(ctx, []uint{id})
}

// loadOrdered loads questions with their choices in the order of ids,
// skipping ids that no longer exist. It returns nil for no ids.
func loadOrdered(ctx context.Context, s *store.Store, ids []uint) ([]models.Question, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	questions, err := s.Questions.WithChoices(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[uint]models.Question, len(questions))
	for _, q := range questions {
		byID[q.ID] = q
	}
	ordered := make([]models.Question, 0, len(ids))
	for _, id := range ids {
		if q, ok := byID[id]; ok {
			ordered = append(ordered, q)
		}
	}
	return ordered, nil
}
