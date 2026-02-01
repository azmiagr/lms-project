package entity

import (
	"time"

	"github.com/google/uuid"
)

type UserSession struct {
	SessionID       uuid.UUID `json:"session_id" gorm:"type:varchar(36);primaryKey"`
	ElearningUserID uuid.UUID `json:"elearning_user_id" gorm:"type:varchar(36);index"`
	TokenHash       string    `json:"token_hash" gorm:"type:varchar(255);index"`
	DeviceInfo      string    `json:"device_info" gorm:"type:varchar(255);"`
	IpAddress       string    `json:"ip_address" gorm:"type:varchar(50);"`
	UserAgent       string    `json:"user_agent" gorm:"type:text;"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
	ExpiredAt       time.Time `json:"expired_at" gorm:"type:timestamp;index"`
	LastActivity    time.Time `json:"last_activity" gorm:"autoUpdateTime"`
}
