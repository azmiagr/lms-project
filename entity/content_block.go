package entity

import (
	"time"

	"github.com/google/uuid"
)

type ContentBlock struct {
	ContentBlockID uuid.UUID `json:"content_block_id" gorm:"type:varchar(36);primaryKey"`
	ContentID      uuid.UUID `json:"content_id" gorm:"type:varchar(36);not null;index"`
	Type           string    `json:"type" gorm:"type:enum('text', 'media', 'quiz');not null"`
	TextContent    string    `json:"text_content" gorm:"type:text"`
	MediaType      *string   `json:"media_type" gorm:"type:enum('image', 'video');"`
	MediaURL       *string   `json:"media_url" gorm:"type:text"`
	Sequence       int       `json:"sequence" gorm:"type:int;default:0"`
	CreatedAt      time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Questions []Question `json:"questions" gorm:"foreignKey:BlockID;constraint:onDelete:CASCADE"`
}
