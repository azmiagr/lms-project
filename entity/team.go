package entity

import (
	"time"

	"github.com/google/uuid"
)

type Team struct {
	TeamID          uuid.UUID `json:"team_id" gorm:"type:varchar(36);primaryKey"`
	ElearningUserID uuid.UUID `json:"elearning_user_id" gorm:"type:varchar(36);not null"`
	Name            string    `json:"name" gorm:"type:varchar(100);not null"`
	StudentCardURL  string    `json:"student_card_url" gorm:"type:varchar(255);not null"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	TeamMembers []TeamMember `json:"team_members" gorm:"foreignKey:TeamID"`
}
