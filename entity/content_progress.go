package entity

import (
	"time"

	"github.com/google/uuid"
)

type ContentProgress struct {
	ProgressID      uuid.UUID  `json:"progress_id" gorm:"type:varchar(36);primaryKey"`
	ElearningUserID uuid.UUID  `json:"elearning_user_id" gorm:"type:varchar(36);index"`
	ContentID       uuid.UUID  `json:"content_id" gorm:"type:varchar(36);index"`
	IsCompleted     bool       `json:"is_completed" gorm:"type:boolean;default:false"`
	CompletedAt     *time.Time `json:"completed_at" gorm:"type:timestamp"`
	CreatedAt       time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}
