package entity

import (
	"time"

	"github.com/google/uuid"
)

type Course struct {
	CourseID    uuid.UUID `json:"course_id" gorm:"type:varchar(36);primaryKey"`
	Name        string    `json:"name" gorm:"type:varchar(255);not null"`
	Description string    `json:"description" gorm:"type:text;not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Topics []Topic `json:"topics" gorm:"foreignKey:CourseID;constraint:onDelete:CASCADE"`
}
