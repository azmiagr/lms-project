package model

import "github.com/google/uuid"

type GetCityResponse struct {
	CityID   uuid.UUID `json:"city_id"`
	CityName string    `json:"city_name"`
}
