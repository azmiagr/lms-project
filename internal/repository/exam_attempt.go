package repository

import (
	"stuudi/entity"
	"stuudi/model"

	"gorm.io/gorm"
)

type IExamAttemptRepository interface {
	GetAttempt(tx *gorm.DB, param model.ExamAttemptParam) (*entity.ExamAttempt, error)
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
