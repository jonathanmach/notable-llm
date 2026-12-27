package store

import (
	"context"
	"errors"
	"notable-llm/backend/models"

	"gorm.io/gorm"
)

// TopicStore stores the topics questions are about.
type TopicStore struct{ db *gorm.DB }

// ErrTopicTooDeep is returned instead of creating a third level of topics.
var ErrTopicTooDeep = errors.New("topics can only go two levels deep")

// FindOrCreate returns the topic called name directly under parent (nil: at
// the top level), creating it if it doesn't exist. The parent must be at the
// top level itself.
func (s *TopicStore) FindOrCreate(ctx context.Context, parent *models.Topic, name string) (*models.Topic, error) {
	t := models.Topic{Name: name}
	if parent != nil {
		if parent.ParentID != nil {
			return nil, ErrTopicTooDeep
		}
		t.ParentID = &parent.ID
	}
	err := s.db.WithContext(ctx).Where("parent_id IS ? AND name = ?", t.ParentID, name).FirstOrCreate(&t).Error
	return &t, err
}

// hasSubtopics is the SQL for models.Topic.HasSubtopics, for a query where
// the topics table is called table.
func hasSubtopics(table string) string {
	return `EXISTS (
		SELECT 1 FROM topics sub JOIN questions sq ON sq.topic_id = sub.id
		WHERE sub.parent_id = ` + table + `.id
	) AS has_subtopics`
}

// preloadTopic loads each question's topic and the one it sits under.
func preloadTopic(tx *gorm.DB) *gorm.DB {
	columns := func(db *gorm.DB) *gorm.DB { return db.Select("topics.*, " + hasSubtopics("topics")) }
	return tx.Preload("Topic", columns).Preload("Topic.Parent", columns)
}

// TopicInUse is a topic with how many questions it has itself, not counting
// the topics under it.
type TopicInUse struct {
	models.Topic
	QuestionCount int `json:"question_count"`
}

// InUse returns the topics that have questions, optionally only counting the
// given sources, plus the topics those sit under. Sorted by name.
func (s *TopicStore) InUse(ctx context.Context, sourceIDs []uint) ([]TopicInUse, error) {
	counts := s.db.Model(&models.Question{}).Select("topic_id, COUNT(*) AS n").
		Where("topic_id IS NOT NULL").Group("topic_id")
	if len(sourceIDs) > 0 {
		counts = counts.Where("data_source_id IN ?", sourceIDs)
	}
	out := []TopicInUse{}
	err := s.db.WithContext(ctx).Raw(`
		WITH counts AS (?)
		SELECT t.*, `+hasSubtopics("t")+`, IFNULL(c.n, 0) AS question_count
		FROM topics t
		LEFT JOIN counts c ON c.topic_id = t.id
		WHERE c.n > 0 OR t.id IN (
			SELECT sub.parent_id FROM topics sub JOIN counts ON counts.topic_id = sub.id
		)
		ORDER BY t.name, t.id
	`, counts).Scan(&out).Error
	return out, err
}
