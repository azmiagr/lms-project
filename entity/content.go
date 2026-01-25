package entity

import (
	"time"

	"github.com/google/uuid"
)

type Content struct {
	ContentID   uuid.UUID `json:"content_id" gorm:"type:varchar(36);primaryKey"`
	TopicID     uuid.UUID `json:"topic_id" gorm:"type:varchar(36);index"`
	Title       string    `json:"title" gorm:"type:varchar(255);not null"`
	Type        string    `json:"type" gorm:"type:enum('quiz', 'materi');not null"`
	Description string    `json:"description" gorm:"type:text;not null"`
	Sequence    int       `json:"sequence" gorm:"type:int;not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	QuizConfiguration QuizConfiguration `json:"quiz_configuration" gorm:"foreignKey:ContentID;constraint:onDelete:CASCADE"`
	ExpHistories      []ExpHistory      `json:"exp_histories" gorm:"foreignKey:ContentID;constraint:onDelete:CASCADE"`
	QuizAttempts      []QuizAttempts    `json:"quiz_attempts" gorm:"foreignKey:ContentID;constraint:onDelete:CASCADE"`
	ContentProgresses []ContentProgress `json:"content_progresses" gorm:"foreignKey:ContentID;constraint:onDelete:CASCADE"`
	Questions         []Question        `json:"questions" gorm:"foreignKey:ContentID;constraint:onDelete:CASCADE"`
	ContentBlocks     []ContentBlock    `json:"content_blocks" gorm:"foreignKey:ContentID;constraint:onDelete:CASCADE"`
}
