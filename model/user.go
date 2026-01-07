package model

import "github.com/google/uuid"

type UserParam struct {
	UserID          uuid.UUID `json:"-"`
	ElearningUserID uuid.UUID `json:"-"`
	GoogleID        *string   `json:"-"`
	Email           string    `json:"-"`
	Username        string    `json:"-"`
	Password        string    `json:"-"`
	RoleID          uuid.UUID `json:"-"`
}
