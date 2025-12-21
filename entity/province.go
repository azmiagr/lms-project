package entity

import (
	"time"

	"github.com/google/uuid"
)

type Province struct {
	ProvinceID uuid.UUID `json:"province_id" gorm:"type:varchar(36);primaryKey"`
	Name       string    `json:"name" gorm:"type:varchar(255);not null"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Cities []City `json:"cities" gorm:"foreignKey:ProvinceID"`
}
