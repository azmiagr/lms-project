package entity

import (
	"time"

	"github.com/google/uuid"
)

type City struct {
	CityID     uuid.UUID `json:"city_id" gorm:"type:varchar(36);primaryKey"`
	ProvinceID uuid.UUID `json:"province_id" gorm:"type:varchar(36);not null"`
	Name       string    `json:"name" gorm:"type:varchar(255);not null"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	ELearningUsers []ELearningUser `json:"elearning_users" gorm:"foreignKey:CityID"`
}
