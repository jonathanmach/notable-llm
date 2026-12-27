package models

import "time"

// All returns one value of every model stored in the database. The schema
// test uses it to check the migrations create what the models expect.
func All() []any {
	return []any{
		&Folder{}, &DataSourceFolder{}, &DataSource{}, &Topic{}, &Question{}, &Choice{},
		&Attempt{}, &AttemptQ{}, &Response{}, &FlaggedQuestion{},
	}
}

type DataSource struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	FolderID           uint      `json:"folder_id"`
	DataSourceFolderID *uint     `gorm:"index" json:"data_source_folder_id"`
	Name               string    `json:"name"`
	Description        string    `json:"description"`
	FilePath           string    `json:"file_path"`
	Format             string    `json:"format"`
	ImportedAt         time.Time `json:"imported_at"`
	QuestionCount      int       `json:"question_count"`
}

type DataSourceFolder struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	FolderID    uint      `gorm:"index" json:"folder_id"`
	ParentID    *uint     `gorm:"index" json:"parent_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// Topic is a subject questions are about, such as "Caching". It can sit under
// another topic, such as "System Design", and is shared by every notebook. A
// name is unique under its parent. Topics go two levels deep, no further.
type Topic struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	ParentID *uint  `gorm:"index" json:"parent_id"`
	Name     string `json:"name"`
	Parent   *Topic `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	// HasSubtopics is whether any question is about a topic under this one.
	// Not a column: the queries that return topics work it out.
	HasSubtopics bool `gorm:"->;-:migration" json:"has_subtopics"`
}

type Question struct {
	ID           uint `gorm:"primaryKey" json:"id"`
	DataSourceID uint `gorm:"uniqueIndex:idx_questions_source_external,priority:1" json:"data_source_id"`
	// ExternalID is the id the question was imported with, unique within its
	// source. Nil when it was imported without one (or before ids were kept).
	ExternalID  *string  `gorm:"uniqueIndex:idx_questions_source_external,priority:2" json:"external_id"`
	Content     string   `json:"content"`
	Explanation string   `json:"explanation"`
	TopicID     *uint    `gorm:"index" json:"topic_id"`
	Topic       *Topic   `gorm:"foreignKey:TopicID" json:"topic"`
	Type        string   `json:"type"`
	Flagged     bool     `json:"flagged"`
	Choices     []Choice `gorm:"foreignKey:QuestionID" json:"choices,omitempty"`
}

type Choice struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	QuestionID uint   `json:"question_id"`
	Label      string `json:"label"`
	Content    string `json:"content"`
	IsCorrect  bool   `json:"is_correct"`
}

type Folder struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ParentID    *uint     `gorm:"index" json:"parent_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Color       string    `json:"color"`
	CreatedAt   time.Time `json:"created_at"`
}

// One play-through of a set of questions in a notebook.
type Attempt struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	FolderID    uint       `json:"folder_id"`
	Mode        string     `json:"mode"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	Score       int        `json:"score"`
	Total       int        `json:"total"`
}

// Question order for an attempt.
type AttemptQ struct {
	ID         uint `gorm:"primaryKey" json:"id"`
	AttemptID  uint `json:"attempt_id"`
	QuestionID uint `json:"question_id"`
	Position   int  `json:"position"`
}

type FlaggedQuestion struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	AttemptID  uint      `gorm:"uniqueIndex:idx_flag_attempt_question,priority:1" json:"attempt_id"`
	QuestionID uint      `gorm:"uniqueIndex:idx_flag_attempt_question,priority:2;index" json:"question_id"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"created_at"`
}

type Response struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	AttemptID  uint      `json:"attempt_id"`
	QuestionID uint      `json:"question_id"`
	ChoiceID   uint      `json:"choice_id"`
	IsCorrect  bool      `json:"is_correct"`
	AnsweredAt time.Time `json:"answered_at"`
}
