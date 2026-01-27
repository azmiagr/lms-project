package entity

import (
	"time"

	"github.com/google/uuid"
)

type Topic struct {
	TopicID     uuid.UUID `json:"topic_id" gorm:"type:varchar(36);primaryKey"`
	CourseID    uuid.UUID `json:"course_id" gorm:"type:varchar(36);index"`
	Name        string    `json:"name" gorm:"type:varchar(255);not null"`
	Description string    `json:"description" gorm:"type:text"`
	Sequence    int       `json:"sequence" gorm:"not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Contents []Content `json:"contents" gorm:"foreignKey:TopicID;constraint:onDelete:CASCADE"`
	Notes    []Note    `json:"notes" gorm:"foreignKey:TopicID;constraint:onDelete:CASCADE"`
}
