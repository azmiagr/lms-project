package entity

import (
	"time"

	"github.com/google/uuid"
)

type OtpCode struct {
	OtpID           uuid.UUID `json:"otp_id" gorm:"type:varchar(36);primaryKey"`
	UserID          uuid.UUID `json:"user_id" gorm:"type:varchar(36);"`
	ELearningUserID uuid.UUID `json:"elearning_user_id" gorm:"type:varchar(36);"`
	Code            string    `json:"code" gorm:"type:varchar(6);not null"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
