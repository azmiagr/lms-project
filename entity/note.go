package entity

import (
	"time"

	"github.com/google/uuid"
)

type Note struct {
	NoteID          uuid.UUID `json:"note_id" gorm:"type:varchar(36);primaryKey"`
	TopicID         uuid.UUID `json:"topic_id" gorm:"type:varchar(36);index;not null"`
	ElearningUserID uuid.UUID `json:"elearning_user_id" gorm:"type:varchar(36);index;not null"`
	Title           string    `json:"title" gorm:"type:varchar(255);not null"`
	Content         string    `json:"content" gorm:"type:text"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
