package entity

import (
	"time"

	"github.com/google/uuid"
)

type Question struct {
	QuestionID   uuid.UUID  `json:"question_id" gorm:"type:varchar(36);primaryKey"`
	ContentID    *uuid.UUID `json:"content_id" gorm:"type:varchar(36);index"`
	ExamID       *uuid.UUID `json:"exam_id" gorm:"type:varchar(36);index"`
	BlockID      *uuid.UUID `json:"block_id" gorm:"type:varchar(36);index"`
	QuestionText string     `json:"question_text" gorm:"type:text;not null"`
	QuestionType string     `json:"question_type" gorm:"type:enum('single','multiple', 'matching');not null"`
	Explanation  *string    `json:"explanation" gorm:"type:text"`
	Difficulty   string     `json:"difficulty" gorm:"type:enum('easy','medium', 'hard');not null;default:'easy'"`
	Points       int        `json:"points" gorm:"type:int;default:1"`
	ImageURL     *string    `json:"image_url" gorm:"type:varchar(255)"`
	Sequence     int        `json:"sequence" gorm:"type:int;not null"`
	CreatedAt    time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time  `json:"updated_at" gorm:"autoUpdateTime"`

	Options          []Option          `json:"options" gorm:"foreignKey:QuestionID;constraint:onDelete:CASCADE"`
	Answers          []QuizAnswer      `json:"answers" gorm:"foreignKey:QuestionID;constraint:onDelete:CASCADE"`
	AttemptQuestions []AttemptQuestion `json:"attempt_questions" gorm:"foreignKey:QuestionID;constraint:onDelete:CASCADE"`
}
