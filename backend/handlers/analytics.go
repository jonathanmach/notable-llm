package handlers

import (
	"net/http"
	"quiz-app/backend/db"
	"quiz-app/backend/models"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

func GetFolderAnalytics(w http.ResponseWriter, r *http.Request) {
	folderID, _ := strconv.Atoi(chi.URLParam(r, "id"))

	var attempts []models.Attempt
	db.DB.Where("folder_id = ? AND completed_at IS NOT NULL", folderID).
		Order("completed_at asc").Find(&attempts)

	if len(attempts) == 0 {
		jsonOK(w, map[string]any{
			"score_over_time": []any{},
			"weak_topics":     []any{},
			"history":         []any{},
			"due_for_review":  []any{},
		})
		return
	}

	attemptIDs := make([]uint, len(attempts))
	for i, a := range attempts {
		attemptIDs[i] = a.ID
	}

	// Score over time
	type ScorePoint struct {
		Date  *time.Time `json:"date"`
		Score int        `json:"score"`
		Total int        `json:"total"`
		Pct   float64    `json:"pct"`
	}
	scoreOverTime := make([]ScorePoint, 0, len(attempts))
	for _, a := range attempts {
		pct := 0.0
		if a.Total > 0 {
			pct = float64(a.Score) / float64(a.Total) * 100
		}
		scoreOverTime = append(scoreOverTime, ScorePoint{Date: a.CompletedAt, Score: a.Score, Total: a.Total, Pct: pct})
	}

	// History
	type HistoryItem struct {
		AttemptID   uint       `json:"attempt_id"`
		QuizName    string     `json:"quiz_name"`
		Mode        string     `json:"mode"`
		Score       int        `json:"score"`
		Total       int        `json:"total"`
		CompletedAt *time.Time `json:"completed_at"`
	}
	history := make([]HistoryItem, 0, len(attempts))
	for _, a := range attempts {
		name := "Quick Quiz"
		if a.QuizID != nil {
			var quiz models.Quiz
			db.DB.First(&quiz, a.QuizID)
			name = quiz.Name
		}
		history = append(history, HistoryItem{
			AttemptID: a.ID, QuizName: name, Mode: a.Mode,
			Score: a.Score, Total: a.Total, CompletedAt: a.CompletedAt,
		})
	}

	// Weak topics
	type WeakTopic struct {
		Topic    string  `json:"topic"`
		Wrong    int     `json:"wrong"`
		Total    int     `json:"total"`
		WrongPct float64 `json:"wrong_pct"`
	}
	weakTopics := []WeakTopic{}
	type row struct {
		Topic string
		Wrong int
		Total int
	}
	var rows []row
	db.DB.Raw(`
		SELECT q.topic,
			   SUM(CASE WHEN r.is_correct = 0 THEN 1 ELSE 0 END) as wrong,
			   COUNT(*) as total
		FROM responses r
		JOIN questions q ON q.id = r.question_id
		WHERE r.attempt_id IN ? AND q.topic != ''
		GROUP BY q.topic
		ORDER BY wrong DESC
	`, attemptIDs).Scan(&rows)
	for _, row := range rows {
		pct := 0.0
		if row.Total > 0 {
			pct = float64(row.Wrong) / float64(row.Total) * 100
		}
		weakTopics = append(weakTopics, WeakTopic{Topic: row.Topic, Wrong: row.Wrong, Total: row.Total, WrongPct: pct})
	}

	// Due for review
	type DueQuestion struct {
		ID      uint   `json:"id"`
		Content string `json:"content"`
		Topic   string `json:"topic"`
	}
	dueQuestions := []DueQuestion{}
	cutoff := time.Now().AddDate(0, 0, -7)
	db.DB.Raw(`
		SELECT DISTINCT q.id, q.content, q.topic
		FROM responses r
		JOIN questions q ON q.id = r.question_id
		WHERE r.attempt_id IN ?
		  AND r.is_correct = 0
		  AND (SELECT COUNT(*) FROM responses r2
		       WHERE r2.question_id = r.question_id
		         AND r2.is_correct = 0
		         AND r2.attempt_id IN ?) >= 2
		  AND q.id NOT IN (
		      SELECT r3.question_id FROM responses r3
		      WHERE r3.is_correct = 1 AND r3.answered_at > ? AND r3.attempt_id IN ?
		  )
	`, attemptIDs, attemptIDs, cutoff, attemptIDs).Scan(&dueQuestions)

	jsonOK(w, map[string]any{
		"score_over_time": scoreOverTime,
		"weak_topics":     weakTopics,
		"history":         history,
		"due_for_review":  dueQuestions,
	})
}
