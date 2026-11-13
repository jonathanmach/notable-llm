package services

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"quiz-app/backend/models"
	"quiz-app/backend/store"
	"time"
)

// Attempts runs play-throughs: starting them from a saved quiz or a random
// selection, recording answers and flags, and completing them.
type Attempts struct {
	store *store.Store
}

func NewAttempts(s *store.Store) *Attempts { return &Attempts{store: s} }

// AttemptDetail is everything needed to show or resume an attempt.
type AttemptDetail struct {
	Attempt   models.Attempt           `json:"attempt"`
	Questions []models.Question        `json:"questions"`
	Responses []models.Response        `json:"responses"`
	Flagged   []models.FlaggedQuestion `json:"flagged"`
}

func (a *Attempts) Detail(ctx context.Context, id uint) (*AttemptDetail, error) {
	attempt, err := a.store.Attempts.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	ids, err := a.store.Attempts.QuestionIDs(ctx, id)
	if err != nil {
		return nil, err
	}
	questions, err := loadOrdered(ctx, a.store, ids)
	if err != nil {
		return nil, err
	}
	responses, err := a.store.Attempts.Responses(ctx, id)
	if err != nil {
		return nil, err
	}
	flagged, err := a.store.Attempts.Flags(ctx, id)
	if err != nil {
		return nil, err
	}
	return &AttemptDetail{Attempt: *attempt, Questions: questions, Responses: responses, Flagged: flagged}, nil
}

// StartFromQuiz starts an attempt of a saved quiz, in quiz order or shuffled.
// An empty mode uses the quiz's own mode.
func (a *Attempts) StartFromQuiz(ctx context.Context, quizID uint, mode string, shuffle bool) (*models.Attempt, error) {
	quiz, err := a.store.Quizzes.Get(ctx, quizID)
	if errors.Is(err, ErrNotFound) {
		return nil, fmt.Errorf("quiz %w", ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	ids, err := a.store.Quizzes.QuestionIDs(ctx, quizID)
	if err != nil {
		return nil, err
	}
	if shuffle {
		rand.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	}
	if mode == "" {
		mode = quiz.Mode
	}
	return a.start(ctx, quiz.FolderID, &quiz.ID, mode, ids)
}

// QuickAttemptInput starts an unsaved attempt. With QuestionIDs those
// questions are used as given; otherwise Count questions (default 10) are
// picked from the notebook, unanswered ones first, matching the filters.
type QuickAttemptInput struct {
	Mode             string   `json:"mode"`
	QuestionIDs      []uint   `json:"question_ids"`
	Count            int      `json:"count"`
	SourceIDs        []uint   `json:"datasources"`
	GroupIDs         []uint   `json:"datasource_folders"`
	Topic            string   `json:"topic"`
	Topics           []string `json:"topics"`
	WrongOnly        bool     `json:"wrong_only"`
	FlaggedOnly      bool     `json:"flagged_only"`
	FilterCombinator string   `json:"filter_combinator"`
}

func (a *Attempts) StartQuick(ctx context.Context, notebookID uint, in QuickAttemptInput) (*models.Attempt, error) {
	ids := in.QuestionIDs
	if len(ids) == 0 {
		inGroups, err := a.store.Groups.SourceIDsUnder(ctx, in.GroupIDs)
		if err != nil {
			return nil, err
		}
		topics := in.Topics
		if in.Topic != "" {
			topics = append(topics, in.Topic)
		}
		count := in.Count
		if count == 0 {
			count = 10
		}
		combinator := in.FilterCombinator
		if combinator != "or" {
			combinator = "and"
		}
		ids, err = a.store.Questions.Pick(ctx, store.PickFilter{
			FolderID:    notebookID,
			SourceIDs:   append(in.SourceIDs, inGroups...),
			Topics:      topics,
			WrongOnly:   in.WrongOnly,
			FlaggedOnly: in.FlaggedOnly,
			Combinator:  combinator,
			Limit:       count,
		})
		if err != nil {
			return nil, err
		}
	}
	if len(ids) == 0 {
		return nil, invalid("no questions available")
	}
	return a.start(ctx, notebookID, nil, in.Mode, ids)
}

func (a *Attempts) start(ctx context.Context, notebookID uint, quizID *uint, mode string, questionIDs []uint) (*models.Attempt, error) {
	attempt := &models.Attempt{
		FolderID:  notebookID,
		QuizID:    quizID,
		Mode:      mode,
		StartedAt: time.Now(),
		Total:     len(questionIDs),
	}
	if err := a.store.Attempts.Create(ctx, attempt, questionIDs); err != nil {
		return nil, fmt.Errorf("create attempt: %w", err)
	}
	return attempt, nil
}

// ActiveAttempt is an unfinished attempt with its progress.
type ActiveAttempt struct {
	models.Attempt
	Answered int    `json:"answered"`
	QuizName string `json:"quiz_name,omitempty"`
}

// ListActive returns a notebook's unfinished attempts, newest first.
func (a *Attempts) ListActive(ctx context.Context, notebookID uint) ([]ActiveAttempt, error) {
	attempts, err := a.store.Attempts.ListActive(ctx, notebookID)
	if err != nil {
		return nil, err
	}
	out := make([]ActiveAttempt, 0, len(attempts))
	for _, at := range attempts {
		answered, err := a.store.Attempts.CountResponses(ctx, at.ID, false)
		if err != nil {
			return nil, err
		}
		aa := ActiveAttempt{Attempt: at, Answered: answered}
		if at.QuizID != nil {
			if aa.QuizName, err = quizName(ctx, a.store, *at.QuizID); err != nil {
				return nil, err
			}
		}
		out = append(out, aa)
	}
	return out, nil
}

// Delete abandons an attempt with its answers and flags. Deleting a missing
// attempt is not an error.
func (a *Attempts) Delete(ctx context.Context, id uint) error {
	return a.store.Attempts.Delete(ctx, []uint{id})
}

type AnswerInput struct {
	QuestionID uint `json:"question_id"`
	ChoiceID   uint `json:"choice_id"`
}

// AnswerResult is the recorded answer plus the question with its choices, so
// the client can show which choice was right.
type AnswerResult struct {
	Response models.Response `json:"response"`
	Question models.Question `json:"question"`
}

// Answer records an answer. A question can be answered once per attempt;
// answering again returns the first answer unchanged.
func (a *Attempts) Answer(ctx context.Context, attemptID uint, in AnswerInput) (*AnswerResult, error) {
	resp, err := a.store.Attempts.FindResponse(ctx, attemptID, in.QuestionID)
	switch {
	case err == nil:
		// already answered
	case errors.Is(err, ErrNotFound):
		choice, err := a.store.Questions.Choice(ctx, in.ChoiceID)
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("choice %w", ErrNotFound)
		}
		if err != nil {
			return nil, err
		}
		resp = &models.Response{
			AttemptID:  attemptID,
			QuestionID: in.QuestionID,
			ChoiceID:   in.ChoiceID,
			IsCorrect:  choice.IsCorrect,
			AnsweredAt: time.Now(),
		}
		if err := a.store.Attempts.CreateResponse(ctx, resp); err != nil {
			return nil, fmt.Errorf("save answer: %w", err)
		}
	default:
		return nil, err
	}
	questions, err := a.store.Questions.WithChoices(ctx, []uint{in.QuestionID})
	if err != nil {
		return nil, err
	}
	res := &AnswerResult{Response: *resp}
	if len(questions) > 0 {
		res.Question = questions[0]
	}
	return res, nil
}

// Complete marks an attempt finished, scores it, and returns its detail.
func (a *Attempts) Complete(ctx context.Context, id uint) (*AttemptDetail, error) {
	attempt, err := a.store.Attempts.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	score, err := a.store.Attempts.CountResponses(ctx, id, true)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	attempt.CompletedAt = &now
	attempt.Score = score
	if err := a.store.Attempts.Save(ctx, attempt); err != nil {
		return nil, fmt.Errorf("save attempt: %w", err)
	}
	return a.Detail(ctx, id)
}

// Flag marks a question in an attempt for later review. Flagging twice keeps
// one flag.
func (a *Attempts) Flag(ctx context.Context, attemptID, questionID uint) (*models.FlaggedQuestion, error) {
	return a.store.Attempts.Flag(ctx, attemptID, questionID)
}

func (a *Attempts) Unflag(ctx context.Context, attemptID, questionID uint) error {
	return a.store.Attempts.Unflag(ctx, attemptID, questionID)
}

// quizName returns a saved quiz's name, or "" if it has been deleted.
func quizName(ctx context.Context, s *store.Store, quizID uint) (string, error) {
	quiz, err := s.Quizzes.Get(ctx, quizID)
	if errors.Is(err, ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return quiz.Name, nil
}
