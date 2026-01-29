package model

import "github.com/google/uuid"

type SchoolParam struct {
	SchoolID uuid.UUID `json:"-"`
}

type SearchSchoolResponse struct {
	SchoolID uuid.UUID `json:"school_id"`
	Name     string    `json:"name"`
}
