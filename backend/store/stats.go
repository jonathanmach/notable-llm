package store

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// StatsStore runs the reporting queries behind notebook analytics.
type StatsStore struct{ db *gorm.DB }

// TopicTally counts answers per topic.
type TopicTally struct {
	TopicID      uint
	Topic        string
	ParentTopic  string // empty at the top level
	HasSubtopics bool   // see models.Topic
	Wrong        int
	Total        int
}

// TopicTallies counts wrong and total answers per topic across the given
// attempts, most wrong first.
func (s *StatsStore) TopicTallies(ctx context.Context, attemptIDs []uint) ([]TopicTally, error) {
	var rows []TopicTally
	err := s.db.WithContext(ctx).Raw(`
		SELECT t.id AS topic_id,
			   t.name AS topic,
			   IFNULL(p.name, '') AS parent_topic,
			   `+hasSubtopics("t")+`,
			   SUM(CASE WHEN r.is_correct = 0 THEN 1 ELSE 0 END) as wrong,
			   COUNT(*) as total
		FROM responses r
		JOIN questions q ON q.id = r.question_id
		JOIN topics t ON t.id = q.topic_id
		LEFT JOIN topics p ON p.id = t.parent_id
		WHERE r.attempt_id IN ?
		GROUP BY t.id
		ORDER BY wrong DESC
	`, attemptIDs).Scan(&rows).Error
	return rows, err
}

// DueQuestion is a question that needs review.
type DueQuestion struct {
	ID      uint   `json:"id"`
	Content string `json:"content"`
	Topic   string `json:"topic"`
}

// DueForReview returns questions answered wrong at least twice in the given
// attempts and not answered right since cutoff.
func (s *StatsStore) DueForReview(ctx context.Context, attemptIDs []uint, cutoff time.Time) ([]DueQuestion, error) {
	out := []DueQuestion{}
	err := s.db.WithContext(ctx).Raw(`
		SELECT DISTINCT q.id, q.content, IFNULL(t.name, '') AS topic
		FROM responses r
		JOIN questions q ON q.id = r.question_id
		LEFT JOIN topics t ON t.id = q.topic_id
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
	`, attemptIDs, attemptIDs, cutoff, attemptIDs).Scan(&out).Error
	return out, err
}
