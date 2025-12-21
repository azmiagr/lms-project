package entity

import (
	"time"

	"github.com/google/uuid"
)

type TeamMember struct {
	TeamMemberID uuid.UUID `json:"team_member_id" gorm:"type:varchar(36);primaryKey"`
	TeamID       uuid.UUID `json:"team_id" gorm:"type:varchar(36);not null"`
	Name         string    `json:"name" gorm:"type:varchar(100);not null"`
	NIS          string    `json:"nis" gorm:"type:varchar(50);not null"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
