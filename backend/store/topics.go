package store

import (
	"context"
	"notable-llm/backend/models"

	"gorm.io/gorm"
)

// TopicStore stores the topics questions are about.
type TopicStore struct{ db *gorm.DB }

// FindOrCreate returns the topic called name directly under parentID (nil:
// at the top level), creating it if it doesn't exist.
func (s *TopicStore) FindOrCreate(ctx context.Context, parentID *uint, name string) (*models.Topic, error) {
	t := models.Topic{ParentID: parentID, Name: name}
	err := s.db.WithContext(ctx).Where("parent_id IS ? AND name = ?", parentID, name).FirstOrCreate(&t).Error
	return &t, err
}

// TopicInUse is a topic with how many questions it has itself, not counting
// the topics under it.
type TopicInUse struct {
	models.Topic
	QuestionCount int `json:"question_count"`
}

// InUse returns the topics that have questions, optionally only counting the
// given sources, plus every topic above them so the tree can be drawn. Sorted
// by name.
func (s *TopicStore) InUse(ctx context.Context, sourceIDs []uint) ([]TopicInUse, error) {
	counts := s.db.Model(&models.Question{}).Select("topic_id, COUNT(*) AS n").
		Where("topic_id IS NOT NULL").Group("topic_id")
	if len(sourceIDs) > 0 {
		counts = counts.Where("data_source_id IN ?", sourceIDs)
	}
	out := []TopicInUse{}
	// UNION (not UNION ALL) drops repeated rows, so a loop in corrupted
	// parent links still ends.
	err := s.db.WithContext(ctx).Raw(`
		WITH RECURSIVE counts AS (?),
		shown(id) AS (
			SELECT topic_id FROM counts
			UNION
			SELECT t.parent_id FROM topics t JOIN shown ON shown.id = t.id
			WHERE t.parent_id IS NOT NULL
		)
		SELECT t.*, IFNULL(c.n, 0) AS question_count
		FROM topics t
		JOIN shown ON shown.id = t.id
		LEFT JOIN counts c ON c.topic_id = t.id
		ORDER BY t.name, t.id
	`, counts).Scan(&out).Error
	return out, err
}
