package entity

import (
	"time"

	"github.com/google/uuid"
)

type Exam struct {
	ExamID       uuid.UUID  `json:"exam_id" gorm:"type:varchar(36);primaryKey"`
	CourseID     uuid.UUID  `json:"course_id" gorm:"type:varchar(36);index"`
	Title        string     `json:"title" gorm:"type:varchar(255);not null"`
	Description  string     `json:"description" gorm:"type:text;not null"`
	ExamCode     string     `json:"exam_code" gorm:"type:varchar(6);unique;not null"`
	Duration     int        `json:"duration" gorm:"type:int;not null"`
	PassingScore float64    `json:"passing_score" gorm:"type:float;default:70"`
	StartTime    *time.Time `json:"start_time" gorm:"type:timestamp"`
	EndTime      *time.Time `json:"end_time" gorm:"type:timestamp"`
	MaxAttempts  int        `json:"max_attempts" gorm:"type:int;default:1"`
	CreatedAt    time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time  `json:"updated_at" gorm:"autoUpdateTime"`

	ExamAttempts []ExamAttempt `json:"exam_attempts" gorm:"foreignKey:ExamID;constraint:onDelete:CASCADE"`
	Questions    []Question    `json:"questions" gorm:"foreignKey:ExamID;constraint:onDelete:CASCADE"`
}
