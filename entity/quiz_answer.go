package entity

import (
	"time"

	"github.com/google/uuid"
)

type QuizAnswer struct {
	AnswerID         uuid.UUID  `json:"answer_id" gorm:"type:varchar(36);primaryKey"`
	AttemptID        uuid.UUID  `json:"attempt_id" gorm:"type:varchar(36);index;not null"`
	QuestionID       uuid.UUID  `json:"question_id" gorm:"type:varchar(36);index"`
	SelectedOptionID *uuid.UUID `json:"selected_option_id" gorm:"type:varchar(36)"`
	SelectedOptions  *string    `json:"selected_options" gorm:"type:text"`
	IsCorrect        bool       `json:"is_correct" gorm:"type:boolean;default:false"`
	CreatedAt        time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}
