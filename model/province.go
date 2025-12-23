package model

import "github.com/google/uuid"

type GetAllProvinceResponse struct {
	ProvinceID   uuid.UUID `json:"province_id"`
	ProvinceName string    `json:"province_name"`
}
