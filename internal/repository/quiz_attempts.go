package repository

import (
	"github.com/azmiagr/lms-project/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IQuizAttemptsRepository interface {
	CreateAttempt(tx *gorm.DB, attempt *entity.QuizAttempts) error
	GetAttemptsByContentID(tx *gorm.DB, contentID uuid.UUID) ([]*entity.QuizAttempts, error)
	GetAttempt(tx *gorm.DB, attemptID uuid.UUID) (*entity.QuizAttempts, error)
	GetActiveAttempt(tx *gorm.DB, contentID, studentID uuid.UUID) (*entity.QuizAttempts, error)
	UpdateAttempt(tx *gorm.DB, attempt *entity.QuizAttempts) error
	GetAttemptsByStudent(tx *gorm.DB, studentID uuid.UUID) ([]*entity.QuizAttempts, error)
}

type QuizAttemptsRepository struct {
	db *gorm.DB
}

func NewQuizAttemptsRepository(db *gorm.DB) IQuizAttemptsRepository {
	return &QuizAttemptsRepository{db: db}
}

func (r *QuizAttemptsRepository) CreateAttempt(tx *gorm.DB, attempt *entity.QuizAttempts) error {
	err := tx.Create(attempt).Error
	if err != nil {
		return err
	}
	return nil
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

func (r *QuizAttemptsRepository) GetActiveAttempt(tx *gorm.DB, contentID, studentID uuid.UUID) (*entity.QuizAttempts, error) {
	var attempt entity.QuizAttempts
	err := tx.Where("content_id = ? AND elearning_user_id = ? AND finished_at IS NULL", contentID, studentID).
		First(&attempt).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &attempt, nil
}

func (r *QuizAttemptsRepository) UpdateAttempt(tx *gorm.DB, attempt *entity.QuizAttempts) error {
	err := tx.Save(attempt).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *QuizAttemptsRepository) GetAttemptsByStudent(tx *gorm.DB, studentID uuid.UUID) ([]*entity.QuizAttempts, error) {
	var attempts []*entity.QuizAttempts
	err := tx.Where("elearning_user_id = ?", studentID).
		Order("started_at DESC").
		Find(&attempts).Error
	if err != nil {
		return nil, err
	}
	return attempts, nil
}
