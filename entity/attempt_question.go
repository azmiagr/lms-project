package entity

import (
	"time"

	"github.com/google/uuid"
)

type AttemptQuestion struct {
	AttemptQuestionID uuid.UUID `json:"attempt_question_id" gorm:"type:varchar(36);primaryKey"`
	AttemptID         uuid.UUID `json:"attempt_id" gorm:"type:varchar(36);index;not null"`
	QuestionID        uuid.UUID `json:"question_id" gorm:"type:varchar(36);index;not null"`
	Sequence          int       `json:"sequence" gorm:"type:int;not null"`
	CreatedAt         time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt         time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
