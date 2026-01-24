package entity

import (
	"time"

	"github.com/google/uuid"
)

type Option struct {
	OptionID     uuid.UUID  `json:"option_id" gorm:"type:varchar(36);primaryKey"`
	QuestionID   uuid.UUID  `json:"question_id" gorm:"type:varchar(36);index"`
	OptionText   string     `json:"option_text" gorm:"type:text;not null"`
	IsCorrect    *bool      `json:"is_correct" gorm:"type:boolean"`
	MatchingPair *uuid.UUID `json:"matching_pair" gorm:"type:varchar(36);"`
	Side         *string    `json:"side" gorm:"type:enum('left', 'right');"`
	Sequence     int        `json:"sequence" gorm:"type:int;not null"`
	CreatedAt    time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time  `json:"updated_at" gorm:"autoUpdateTime"`

	QuizAnswers []QuizAnswer `json:"quiz_answers" gorm:"foreignKey:SelectedOptionID;references:OptionID;constraint:onDelete:CASCADE"`
}
