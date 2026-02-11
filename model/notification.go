package model

import (
	"time"

	"github.com/google/uuid"
)

type NotificationListResponse struct {
	Notifications []NotificationItem `json:"notifications"`
	Total         int                `json:"total"`
	Page          int                `json:"page"`
	PerPage       int                `json:"per_page"`
}

type NotificationItem struct {
	NotificationID uuid.UUID  `json:"notification_id"`
	Type           string     `json:"type"`
	Title          string     `json:"title"`
	Message        string     `json:"message"`
	ReferenceID    *uuid.UUID `json:"reference_id,omitempty"`
	ReferenceType  *string    `json:"reference_type,omitempty"`
	CourseID       uuid.UUID  `json:"course_id"`
	CourseName     string     `json:"course_name"`
	IsRead         bool       `json:"is_read"`
	CreatedAt      time.Time  `json:"created_at"`
}

type UnreadCountResponse struct {
	UnreadCount int `json:"unread_count"`
}
