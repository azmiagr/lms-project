package model

import (
	"time"

	"github.com/google/uuid"
)

type CreateExamRequest struct {
	Title        string     `json:"title" binding:"required,min=3,max=255"`
	Description  *string    `json:"description"`
	Duration     int        `json:"duration" binding:"required,min=1"`
	PassingScore float64    `json:"passing_score" binding:"required,min=0,max=100"`
	StartTime    *time.Time `json:"start_time"`
	EndTime      *time.Time `json:"end_time"`
	MaxAttempts  *int       `json:"max_attempts" binding:"omitempty,min=1"`
}

type ExamResponse struct {
	ExamID       uuid.UUID  `json:"exam_id"`
	CourseID     uuid.UUID  `json:"course_id"`
	Title        string     `json:"title"`
	Description  *string    `json:"description"`
	ExamCode     string     `json:"exam_code"`
	Duration     int        `json:"duration"`
	PassingScore float64    `json:"passing_score"`
	StartTime    *time.Time `json:"start_time"`
	EndTime      *time.Time `json:"end_time"`
	MaxAttempts  int        `json:"max_attempts"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type ExamParam struct {
	ExamID   uuid.UUID `json:"-"`
	ExamCode string    `json:"-"`
}

type UpdateExamRequest struct {
	Title        *string    `json:"title" binding:"omitempty,min=3,max=255"`
	Description  *string    `json:"description"`
	Duration     *int       `json:"duration" binding:"omitempty,min=1"`
	PassingScore *float64   `json:"passing_score" binding:"omitempty,min=0,max=100"`
	StartTime    *time.Time `json:"start_time"`
	EndTime      *time.Time `json:"end_time"`
	MaxAttempts  *int       `json:"max_attempts" binding:"omitempty,min=1"`
}
