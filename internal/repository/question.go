package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IQuestionRepository interface {
	CreateQuestion(tx *gorm.DB, question *entity.Question) error
	UpdateQuestion(tx *gorm.DB, question *entity.Question) error
	DeleteQuestion(tx *gorm.DB, questionID uuid.UUID) error
	GetQuestion(tx *gorm.DB, param model.QuestionParam) (*entity.Question, error)
	GetNextSequence(tx *gorm.DB, contentID uuid.UUID) (int, error)
	GetQuestionByContentID(tx *gorm.DB, contentID uuid.UUID) ([]*entity.Question, error)
	GetQuestionByExamID(tx *gorm.DB, examID uuid.UUID) ([]*entity.Question, error)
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

func (r *QuestionRepository) GetNextSequence(tx *gorm.DB, contentID uuid.UUID) (int, error) {
	var maxSequence int
	err := tx.Model(&entity.Question{}).
		Where("content_id = ?", contentID).
		Select("COALESCE(MAX(sequence), 0)").
		Scan(&maxSequence).Error
	if err != nil {
		return 0, err
	}

	return maxSequence + 1, nil
}

func (r *QuestionRepository) GetQuestion(tx *gorm.DB, param model.QuestionParam) (*entity.Question, error) {
	var question *entity.Question
	err := tx.Where(&param).Preload("Options").First(&question).Error
	if err != nil {
		return nil, err
	}
	return question, nil
}

func (r *QuestionRepository) GetQuestionByContentID(tx *gorm.DB, contentID uuid.UUID) ([]*entity.Question, error) {
	var questions []*entity.Question
	err := tx.Where("content_id = ?", contentID).
		Preload("Options").
		Order("sequence ASC").
		Find(&questions).Error
	if err != nil {
		return nil, err
	}
	return questions, nil
}

func (r *QuestionRepository) GetQuestionByExamID(tx *gorm.DB, examID uuid.UUID) ([]*entity.Question, error) {
	var questions []*entity.Question
	err := tx.Where("exam_id = ?", examID).
		Preload("Options").
		Order("sequence ASC").
		Find(&questions).Error
	if err != nil {
		return nil, err
	}
	return questions, nil
}
