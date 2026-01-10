package entity

import (
	"time"

	"github.com/google/uuid"
)

type CourseEnrollment struct {
	CourseID        uuid.UUID `gorm:"type:varchar(36);primaryKey"`
	ElearningUserID uuid.UUID `gorm:"type:varchar(36);primaryKey"`
	CreatedAt       time.Time `gorm:"autoCreateTime"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime"`
}

func (CourseEnrollment) TableName() string {
	return "course_enrollment"
}
