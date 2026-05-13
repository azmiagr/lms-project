package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IQuizConfigurationRepository interface {
	CreateOrUpdateConfig(tx *gorm.DB, config *entity.QuizConfiguration) error
	GetConfig(tx *gorm.DB, param model.ConfigParam) (*entity.QuizConfiguration, error)
	CountQuestionsByContentID(tx *gorm.DB, contentID uuid.UUID) (int, error)
}

type QuizConfigurationRepository struct {
	db *gorm.DB
}

func NewQuizConfigurationRepository(db *gorm.DB) IQuizConfigurationRepository {
	return &QuizConfigurationRepository{db: db}
}

func (r *QuizConfigurationRepository) CreateOrUpdateConfig(tx *gorm.DB, config *entity.QuizConfiguration) error {
	var existingConfig *entity.QuizConfiguration
	err := tx.Where("content_id = ?", config.ContentID).First(&existingConfig).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return tx.Create(config).Error
		}
		return err
	}

	config.QuizConfigurationID = existingConfig.QuizConfigurationID
	config.CreatedAt = existingConfig.CreatedAt

	err = tx.Save(config).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *QuizConfigurationRepository) GetConfig(tx *gorm.DB, param model.ConfigParam) (*entity.QuizConfiguration, error) {
	var config *entity.QuizConfiguration
	err := tx.Where(&param).First(&config).Error
	if err != nil {
		return nil, err
	}
	return config, nil
}

func (r *QuizConfigurationRepository) CountQuestionsByContentID(tx *gorm.DB, contentID uuid.UUID) (int, error) {
	var count int64
	err := tx.Model(&entity.Question{}).
		Where("content_id = ?", contentID).
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return int(count), nil
}
