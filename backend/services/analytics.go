package services

import (
	"context"
	"notable-llm/backend/store"
	"time"
)

// Analytics reports progress across a notebook's completed attempts.
type Analytics struct {
	store *store.Store
}

func NewAnalytics(s *store.Store) *Analytics { return &Analytics{store: s} }

type ScorePoint struct {
	Date  *time.Time `json:"date"`
	Score int        `json:"score"`
	Total int        `json:"total"`
	Pct   float64    `json:"pct"`
}

type HistoryItem struct {
	AttemptID   uint       `json:"attempt_id"`
	Mode        string     `json:"mode"`
	Score       int        `json:"score"`
	Total       int        `json:"total"`
	CompletedAt *time.Time `json:"completed_at"`
}

type WeakTopic struct {
	TopicID      uint    `json:"topic_id"`
	Topic        string  `json:"topic"`
	ParentTopic  string  `json:"parent_topic"` // empty at the top level
	HasSubtopics bool    `json:"has_subtopics"`
	Wrong        int     `json:"wrong"`
	Total        int     `json:"total"`
	WrongPct     float64 `json:"wrong_pct"`
}

type NotebookAnalytics struct {
	ScoreOverTime []ScorePoint        `json:"score_over_time"`
	WeakTopics    []WeakTopic         `json:"weak_topics"`
	History       []HistoryItem       `json:"history"`
	DueForReview  []store.DueQuestion `json:"due_for_review"`
}

// reviewDays: a question stays due until it's answered right within this
// many days.
const reviewDays = 7

func (a *Analytics) ForNotebook(ctx context.Context, notebookID uint) (*NotebookAnalytics, error) {
	out := &NotebookAnalytics{
		ScoreOverTime: []ScorePoint{},
		WeakTopics:    []WeakTopic{},
		History:       []HistoryItem{},
		DueForReview:  []store.DueQuestion{},
	}
	attempts, err := a.store.Attempts.ListCompleted(ctx, notebookID)
	if err != nil || len(attempts) == 0 {
		return out, err
	}

	attemptIDs := make([]uint, len(attempts))
	for i, at := range attempts {
		attemptIDs[i] = at.ID
		out.ScoreOverTime = append(out.ScoreOverTime, ScorePoint{
			Date: at.CompletedAt, Score: at.Score, Total: at.Total, Pct: percent(at.Score, at.Total),
		})
		out.History = append(out.History, HistoryItem{
			AttemptID: at.ID, Mode: at.Mode,
			Score: at.Score, Total: at.Total, CompletedAt: at.CompletedAt,
		})
	}

	tallies, err := a.store.Stats.TopicTallies(ctx, attemptIDs)
	if err != nil {
		return nil, err
	}
	for _, t := range tallies {
		out.WeakTopics = append(out.WeakTopics, WeakTopic{
			TopicID: t.TopicID, Topic: t.Topic, ParentTopic: t.ParentTopic, HasSubtopics: t.HasSubtopics,
			Wrong: t.Wrong, Total: t.Total, WrongPct: percent(t.Wrong, t.Total),
		})
	}

	due, err := a.store.Stats.DueForReview(ctx, attemptIDs, time.Now().AddDate(0, 0, -reviewDays))
	if err != nil {
		return nil, err
	}
	if due != nil {
		out.DueForReview = due
	}
	return out, nil
}

func percent(part, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole) * 100
}
