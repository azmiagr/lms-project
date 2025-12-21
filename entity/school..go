package entity

import (
	"time"

	"github.com/google/uuid"
)

type School struct {
	SchoolID  uuid.UUID `json:"school_id" gorm:"type:varchar(36);primaryKey"`
	Name      string    `json:"name" gorm:"type:varchar(255);not null"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	ELearningUsers []ELearningUser `json:"elearning_users" gorm:"foreignKey:SchoolID"`
}
