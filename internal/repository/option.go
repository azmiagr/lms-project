package repository

import (
	"github.com/azmiagr/lms-project/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IOptionRepository interface {
	CreateOption(tx *gorm.DB, option *entity.Option) error
	DeleteOptionsByQuestionID(tx *gorm.DB, questionID uuid.UUID) error
	GetOptionsByQuestionID(tx *gorm.DB, questionID uuid.UUID) ([]*entity.Option, error)
}

type OptionRepository struct {
	db *gorm.DB
}

func NewOptionRepository(db *gorm.DB) IOptionRepository {
	return &OptionRepository{db: db}
}

func (r *OptionRepository) CreateOption(tx *gorm.DB, option *entity.Option) error {
	err := tx.Create(option).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *OptionRepository) DeleteOptionsByQuestionID(tx *gorm.DB, questionID uuid.UUID) error {
	err := tx.Where("question_id = ?", questionID).Delete(&entity.Option{}).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *OptionRepository) GetOptionsByQuestionID(tx *gorm.DB, questionID uuid.UUID) ([]*entity.Option, error) {
	var options []*entity.Option
	err := tx.Where("question_id = ?", questionID).Find(&options).Error
	if err != nil {
		return nil, err
	}

	return options, nil
}
