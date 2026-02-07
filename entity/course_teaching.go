package entity

import (
	"time"

	"github.com/google/uuid"
)

type CourseTeaching struct {
	ElearningUserID uuid.UUID `json:"elearning_user_id" gorm:"type:varchar(36);primaryKey"`
	CourseID        uuid.UUID `json:"course_id" gorm:"type:varchar(36);primaryKey"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (CourseTeaching) TableName() string {
	return "course_teaching"
}
