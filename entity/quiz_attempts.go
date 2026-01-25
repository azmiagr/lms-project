package entity

import (
	"time"

	"github.com/google/uuid"
)

type QuizAttempts struct {
	AttemptID       uuid.UUID  `json:"attempt_id" gorm:"type:varchar(36);primaryKey"`
	ElearningUserID uuid.UUID  `json:"elearning_user_id" gorm:"type:varchar(36);index"`
	ContentID       uuid.UUID  `json:"content_id" gorm:"type:varchar(36);index"`
	Score           *float64   `json:"score" gorm:"type:decimal;default:0"`
	TotalQuestion   int        `json:"total_question" gorm:"type:int;not null"`
	CorrectAnswer   int        `json:"correct_answer" gorm:"type:int;default:0"`
	StartedAt       time.Time  `json:"started_at" gorm:"type:timestamp;not null"`
	FinishedAt      *time.Time `json:"finished_at" gorm:"type:timestamp"`
	CreatedAt       time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time  `json:"updated_at" gorm:"autoUpdateTime"`

	Answers []QuizAnswer `json:"answers" gorm:"foreignKey:AttemptID"`
}
