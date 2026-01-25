package entity

import (
	"time"

	"github.com/google/uuid"
)

type ExpHistory struct {
	ExpHistoryID    uuid.UUID  `json:"exp_history_id" gorm:"type:varchar(36);primaryKey"`
	ElearningUserID uuid.UUID  `json:"elearning_user_id" gorm:"type:varchar(36);index;not null"`
	ContentID       *uuid.UUID `json:"content_id" gorm:"type:varchar(36);index"`
	ExpEarned       int        `json:"exp_earned" gorm:"type:int;not null"`
	Reason          string     `json:"reason" gorm:"type:varchar(50);not null"`
	CreatedAt       time.Time  `json:"created_at" gorm:"autoCreateTime;index"`
}
