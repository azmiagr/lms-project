package model

import (
	"time"

	"github.com/google/uuid"
)

type CreateTopicRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
}

type CreateTopicResponse struct {
	TopicID     uuid.UUID `json:"topic_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Sequence    int       `json:"sequence"`
	CreatedAt   time.Time `json:"created_at"`
}

type TopicParam struct {
	TopicID uuid.UUID `json:"-"`
}

type UpdateTopicRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

type UpdateTopicResponse struct {
	TopicID     uuid.UUID `json:"topic_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Sequence    int       `json:"sequence"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ReorderTopicsRequest struct {
	TopicOrders []TopicOrder `json:"topic_orders" binding:"required,min=1"`
}
type TopicOrder struct {
	TopicID  uuid.UUID `json:"topic_id" binding:"required"`
	Sequence int       `json:"sequence" binding:"required,min=1"`
}

type GetTopicsResponse struct {
	CourseID   uuid.UUID           `json:"course_id"`
	CourseName string              `json:"course_name"`
	Topics     []TopicWithContents `json:"topics"`
}

type TopicWithContents struct {
	TopicID           uuid.UUID        `json:"topic_id"`
	Title             string           `json:"title"`
	Description       string           `json:"description"`
	Sequence          int              `json:"sequence"`
	Status            string           `json:"status,omitempty"`
	TotalContents     int              `json:"total_contents"`
	CompletedContents int              `json:"completed_contents"`
	IsCompleted       bool             `json:"is_completed"`
	Contents          []ContentSummary `json:"contents"`
}

type ContentSummary struct {
	ContentID   uuid.UUID `json:"content_id"`
	Title       string    `json:"title"`
	Type        string    `json:"type"`
	Sequence    int       `json:"sequence"`
	TotalBlocks int       `json:"total_blocks"`
	IsCompleted bool      `json:"is_completed"`
}
