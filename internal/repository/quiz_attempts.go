package repository

import (
	"stuudi/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IQuizAttemptsRepository interface {
	GetAttemptsByContentID(tx *gorm.DB, contentID uuid.UUID) ([]*entity.QuizAttempts, error)
	GetAttempt(tx *gorm.DB, attemptID uuid.UUID) (*entity.QuizAttempts, error)
}

type QuizAttemptsRepository struct {
	db *gorm.DB
}

func NewQuizAttemptsRepository(db *gorm.DB) IQuizAttemptsRepository {
	return &QuizAttemptsRepository{db: db}
}

func (r *QuizAttemptsRepository) GetAttemptsByContentID(tx *gorm.DB, contentID uuid.UUID) ([]*entity.QuizAttempts, error) {
	var attempts []*entity.QuizAttempts
	err := tx.Where("content_id = ?", contentID).
		Order("started_at DESC").
		Find(&attempts).Error
	if err != nil {
		return nil, err
	}
	return attempts, nil
}

func (r *QuizAttemptsRepository) GetAttempt(tx *gorm.DB, attemptID uuid.UUID) (*entity.QuizAttempts, error) {
	var attempt entity.QuizAttempts
	err := tx.Where("attempt_id = ?", attemptID).
		First(&attempt).Error
	if err != nil {
		return nil, err
	}
	return &attempt, nil
}
