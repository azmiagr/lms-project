package model

import (
	"time"

	"github.com/google/uuid"
)

type CreateCourseRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
}

type CourseResponse struct {
	CourseID       uuid.UUID `json:"course_id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	ImageURL       string    `json:"image_url"`
	EnrollmentCode string    `json:"enrollment_code"`
	CreatedAt      time.Time `json:"created_at"`
}
