package entity

import (
	"time"

	"github.com/google/uuid"
)

type QuizConfiguration struct {
	QuizConfigurationID  uuid.UUID `json:"quiz_configuration_id" gorm:"type:varchar(36);primaryKey"`
	ContentID            uuid.UUID `json:"content_id" gorm:"type:varchar(36);index"`
	TotalQuestionsInBank int       `json:"total_questions_in_bank" gorm:"type:int;not null;default:0"`
	QuestionsToShow      int       `json:"questions_to_show" gorm:"type:int;not null"`
	IsRandomOrder        bool      `json:"is_random_order" gorm:"type:boolean;default:false"`
	IsRandomSelection    bool      `json:"is_random_selection" gorm:"type:boolean;default:false"`
	PassingScore         float64   `json:"passing_score" gorm:"type:decimal(5,2);default:60.00"`
	TimeLimitMinutes     *int      `json:"time_limit_minutes" gorm:"type:int"`
	CreatedAt            time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt            time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
