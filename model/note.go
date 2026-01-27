package model

import (
	"time"

	"github.com/google/uuid"
)

type CreateNoteRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
}

type UpdateNoteRequest struct {
	Title   *string `json:"title"`
	Content *string `json:"content"`
}

type CreateNoteResponse struct {
	NoteID    uuid.UUID `json:"note_id"`
	TopicID   uuid.UUID `json:"topic_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type UpdateNoteResponse struct {
	NoteID    uuid.UUID `json:"note_id"`
	TopicID   uuid.UUID `json:"topic_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GetTopicNotesResponse struct {
	Notes []NoteItem `json:"notes"`
}

type NoteItem struct {
	NoteID    uuid.UUID `json:"note_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NoteSummary struct {
	NoteID    uuid.UUID `json:"note_id"`
	Title     string    `json:"title"`
	TopicID   uuid.UUID `json:"topic_id"`
	TopicName string    `json:"topic_name"`
}
