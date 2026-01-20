package repository

import (
	"stuudi/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IOptionRepository interface {
	CreateOption(tx *gorm.DB, option *entity.Option) error
	DeleteOptionsByQuestionID(tx *gorm.DB, questionID uuid.UUID) error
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
