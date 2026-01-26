package entity

import (
	"time"

	"github.com/google/uuid"
)

type ExamAttempt struct {
	AttemptID       uuid.UUID  `json:"attempt_id" gorm:"type:varchar(36);primaryKey"`
	ElearningUserID uuid.UUID  `json:"elearning_user_id" gorm:"type:varchar(36);index"`
	ExamID          uuid.UUID  `json:"exam_id" gorm:"type:varchar(36);index"`
	Score           *float64   `json:"score" gorm:"type:decimal(5,2);default:0"`
	TotalQuestion   int        `json:"total_question" gorm:"type:int;not null"`
	CorrectAnswer   int        `json:"correct_answer" gorm:"type:int;default:0"`
	IsPassed        bool       `json:"is_passed" gorm:"type:boolean;default:false"`
	StartedAt       time.Time  `json:"started_at" gorm:"type:timestamp;not null"`
	SubmittedAt     *time.Time `json:"submitted_at" gorm:"type:timestamp"`
	CreatedAt       time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time  `json:"updated_at" gorm:"autoUpdateTime"`

	Answers []ExamAnswer `json:"answers" gorm:"foreignKey:AttemptID;constraint:onDelete:CASCADE"`
}
