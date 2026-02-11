package entity

import (
	"time"

	"github.com/google/uuid"
)

type ELearningUser struct {
	ElearningUserID uuid.UUID  `json:"elearning_user_id" gorm:"type:varchar(36);primaryKey"`
	RoleID          uuid.UUID  `json:"role_id" gorm:"type:varchar(36);not null"`
	SchoolID        *uuid.UUID `json:"school_id" gorm:"type:varchar(36);"`
	CityID          *uuid.UUID `json:"city_id" gorm:"type:varchar(36);"`
	Username        string     `json:"username" gorm:"type:varchar(100);unique"`
	FirstName       string     `json:"first_name" gorm:"type:varchar(100);not null"`
	LastName        string     `json:"last_name" gorm:"type:varchar(100);"`
	Email           *string    `json:"email" gorm:"type:varchar(100);unique"`
	NIS             string     `json:"nis" gorm:"type:varchar(50);"`
	Password        string     `json:"password" gorm:"type:varchar(80);not null"`
	Status          string     `json:"status" gorm:"type:enum('active','inactive');default:'inactive'"`
	TotalExp        int        `json:"total_exp" gorm:"type:int;default:0"`
	CreatedAt       time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time  `json:"updated_at" gorm:"autoUpdateTime"`

	Notifications     []Notification    `json:"notifications" gorm:"foreignKey:ElearningUserID;constraint:onDelete:CASCADE"`
	UserSession       UserSession       `json:"user_session" gorm:"foreignKey:ElearningUserID;constraint:onDelete:CASCADE"`
	Team              *Team             `json:"team" gorm:"foreignKey:ElearningUserID"`
	QuizAttempts      []QuizAttempts    `json:"quiz_attempts" gorm:"foreignKey:ElearningUserID"`
	ExamAttempts      []ExamAttempt     `json:"exam_attempts" gorm:"foreignKey:ElearningUserID"`
	ContentProgresses []ContentProgress `json:"content_progresses" gorm:"foreignKey:ElearningUserID"`
	ExpHistories      []ExpHistory      `json:"exp_histories" gorm:"foreignKey:ElearningUserID;constraint:onDelete:CASCADE"`
	OtpCodes          []OtpCode         `json:"otp_codes" gorm:"foreignKey:ElearningUserID"`
	Notes             []Note            `json:"notes" gorm:"foreignKey:ElearningUserID;constraint:onDelete:CASCADE"`
	EnrolledCourses   []Course          `gorm:"many2many:course_enrollment;foreignKey:ElearningUserID;joinForeignKey:ElearningUserID;References:CourseID;joinReferences:CourseID"`
	TeachingCourses   []Course          `gorm:"many2many:course_teaching;foreignKey:ElearningUserID;joinForeignKey:ElearningUserID;References:CourseID;joinReferences:CourseID"`
}
