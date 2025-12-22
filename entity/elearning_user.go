package entity

import (
	"time"

	"github.com/google/uuid"
)

type ELearningUser struct {
	ElearningUserID uuid.UUID `json:"elearning_user_id" gorm:"type:varchar(36);primaryKey"`
	RoleID          uuid.UUID `json:"role_id" gorm:"type:varchar(36);not null"`
	SchoolID        uuid.UUID `json:"school_id" gorm:"type:varchar(36);not null"`
	CityID          uuid.UUID `json:"city_id" gorm:"type:varchar(36);not null"`
	FirstName       string    `json:"first_name" gorm:"type:varchar(100);not null"`
	LastName        string    `json:"last_name" gorm:"type:varchar(100);not null"`
	Email           string    `json:"email" gorm:"type:varchar(100);not null;unique"`
	Password        string    `json:"password" gorm:"type:varchar(80);not null"`
	Status          string    `json:"status" gorm:"type:enum('active','inactive');default:'inactive'"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Team     Team      `json:"team" gorm:"foreignKey:ElearningUserID"`
	OtpCodes []OtpCode `json:"otp_codes" gorm:"foreignKey:ElearningUserID"`
}
