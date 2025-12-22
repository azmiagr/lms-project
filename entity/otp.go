package entity

import (
	"time"

	"github.com/google/uuid"
)

type OtpCode struct {
	OtpID           uuid.UUID  `json:"otp_id" gorm:"type:varchar(36);primaryKey;column:otp_id"`
	UserID          *uuid.UUID `json:"user_id" gorm:"type:varchar(36);column:user_id"`
	ElearningUserID *uuid.UUID `json:"elearning_user_id" gorm:"type:varchar(36);column:elearning_user_id"`
	Code            string     `json:"code" gorm:"type:varchar(6);not null"`
	CreatedAt       time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}
