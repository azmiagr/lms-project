package entity

import (
	"time"

	"github.com/google/uuid"
)

type Notification struct {
	NotificationID  uuid.UUID  `json:"notification_id" gorm:"type:varchar(36);primaryKey;"`
	ElearningUserID uuid.UUID  `json:"elearning_user_id" gorm:"type:varchar(36);not null"`
	CourseID        uuid.UUID  `json:"course_id" gorm:"type:varchar(36);not null"`
	Type            string     `json:"type" gorm:"type:enum('new_topic','new_content','exam_reminder');not null"`
	Title           string     `json:"title" gorm:"type:varchar(255);not null"`
	Message         string     `json:"message" gorm:"type:text;not null"`
	ReferencesID    *uuid.UUID `json:"references_id" gorm:"type:varchar(36);"`
	ReferencesType  *string    `json:"references_type" gorm:"type:enum('topic','content','exam');"`
	IsRead          bool       `json:"is_read" gorm:"type:boolean;not null;default:false"`
	CreatedAt       time.Time  `json:"created_at" gorm:"autoCreateTime"`
}
