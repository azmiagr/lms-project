package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IExamAttemptRepository interface {
	GetAttempt(tx *gorm.DB, param model.ExamAttemptParam) (*entity.ExamAttempt, error)
	CreateAttemptQuestions(tx *gorm.DB, attemptQuestions []*entity.AttemptQuestion) error
	GetAttemptQuestionsByAttemptID(tx *gorm.DB, attemptID uuid.UUID) ([]*entity.AttemptQuestion, error)
}

type ExamAttemptRepository struct {
	db *gorm.DB
}

func NewExamAttemptRepository(db *gorm.DB) IExamAttemptRepository {
	return &ExamAttemptRepository{db: db}
}

func (r *ExamAttemptRepository) GetAttempt(tx *gorm.DB, param model.ExamAttemptParam) (*entity.ExamAttempt, error) {
	var attempt entity.ExamAttempt
	err := tx.Where(&param).First(&attempt).Error
	if err != nil {
		return nil, err
	}
	return &attempt, nil
}

func (r *ExamAttemptRepository) CreateAttemptQuestions(tx *gorm.DB, attemptQuestions []*entity.AttemptQuestion) error {
	if len(attemptQuestions) == 0 {
		return nil
	}

	return tx.Create(&attemptQuestions).Error
}

func (r *ExamAttemptRepository) GetAttemptQuestionsByAttemptID(tx *gorm.DB, attemptID uuid.UUID) ([]*entity.AttemptQuestion, error) {
	var attemptQuestions []*entity.AttemptQuestion
	err := tx.Where("attempt_id = ?", attemptID).
		Order("sequence ASC").
		Find(&attemptQuestions).Error
	if err != nil {
		return nil, err
	}

	return attemptQuestions, nil
}
