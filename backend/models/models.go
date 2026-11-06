package models

import "time"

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

type Question struct {
	ID           uint     `gorm:"primaryKey" json:"id"`
	DataSourceID uint     `json:"data_source_id"`
	Content      string   `json:"content"`
	Explanation  string   `json:"explanation"`
	Topic        string   `json:"topic"`
	Type         string   `json:"type"`
	Flagged      bool     `json:"flagged"`
	Choices      []Choice `gorm:"foreignKey:QuestionID" json:"choices,omitempty"`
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

// Saved, named quiz — defines a reusable question set.
type Quiz struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	FolderID  uint      `json:"folder_id"`
	Name      string    `json:"name"`
	Mode      string    `json:"mode"`
	CreatedAt time.Time `json:"created_at"`
}

// Canonical question order for a saved quiz.
type QuizQuestion struct {
	ID         uint `gorm:"primaryKey" json:"id"`
	QuizID     uint `json:"quiz_id"`
	QuestionID uint `json:"question_id"`
	Position   int  `json:"position"`
}

// One play-through — tied to a saved quiz or ephemeral (QuizID nil).
type Attempt struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	FolderID    uint       `json:"folder_id"`
	QuizID      *uint      `json:"quiz_id"`
	Mode        string     `json:"mode"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	Score       int        `json:"score"`
	Total       int        `json:"total"`
}

// Actual question order for a specific attempt (may differ from QuizQuestion for retakes).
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
