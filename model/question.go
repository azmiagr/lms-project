package model

import "github.com/google/uuid"

type QuestionParam struct {
	QuestionID uuid.UUID `json:"-"`
}
