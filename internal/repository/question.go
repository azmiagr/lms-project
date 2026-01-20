package repository

import (
	"stuudi/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IQuestionRepository interface {
	CreateQuestion(tx *gorm.DB, question *entity.Question) error
	UpdateQuestion(tx *gorm.DB, question *entity.Question) error
	DeleteQuestion(tx *gorm.DB, questionID uuid.UUID) error
}

type QuestionRepository struct {
	db *gorm.DB
}

func NewQuestionRepository(db *gorm.DB) IQuestionRepository {
	return &QuestionRepository{db: db}
}

func (r *QuestionRepository) CreateQuestion(tx *gorm.DB, question *entity.Question) error {
	err := tx.Create(question).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *QuestionRepository) UpdateQuestion(tx *gorm.DB, question *entity.Question) error {
	err := tx.Save(question).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *QuestionRepository) DeleteQuestion(tx *gorm.DB, questionID uuid.UUID) error {
	err := tx.Delete(&entity.Question{}, "question_id = ?", questionID).Error
	if err != nil {
		return err
	}
	return nil
}
