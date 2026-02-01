package entity

import (
	"time"

	"github.com/google/uuid"
)

type TabSwitch struct {
	TabSwitchID uuid.UUID `json:"tab_switch_id" gorm:"type:varchar(36);primaryKey"`
	AttemptID   uuid.UUID `json:"attempt_id" gorm:"type:varchar(36);index"`
	SwitchAt    time.Time `json:"switch_at" gorm:"type:timestamp;not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
}
