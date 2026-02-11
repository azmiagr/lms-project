package entity

import (
	"time"

	"github.com/google/uuid"
)

type Course struct {
	CourseID       uuid.UUID `json:"course_id" gorm:"type:varchar(36);primaryKey"`
	Name           string    `json:"name" gorm:"type:varchar(255);not null"`
	Description    string    `json:"description" gorm:"type:text;not null"`
	ImageURL       string    `json:"image_url" gorm:"type:varchar(255)"`
	EnrollmentCode string    `json:"enrollment_code" gorm:"type:varchar(6);unique;not null"`
	CreatedAt      time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Exams            []Exam          `json:"exams" gorm:"foreignKey:CourseID;constraint:onDelete:CASCADE"`
	Topics           []Topic         `json:"topics" gorm:"foreignKey:CourseID;constraint:onDelete:CASCADE"`
	EnrolledStudents []ELearningUser `gorm:"many2many:course_enrollment;foreignKey:CourseID;joinForeignKey:CourseID;References:ElearningUserID;joinReferences:ElearningUserID;constraint:OnDelete:CASCADE"`
	Teachers         []ELearningUser `gorm:"many2many:course_teaching;foreignKey:CourseID;joinForeignKey:CourseID;References:ElearningUserID;joinReferences:ElearningUserID;constraint:OnDelete:CASCADE"`
	Notifications    []Notification  `json:"notifications" gorm:"foreignKey:CourseID;constraint:onDelete:CASCADE"`
}
