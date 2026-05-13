package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IExpHistoryRepository interface {
	CreateExpHistory(tx *gorm.DB, history *entity.ExpHistory) error
	GetExpHistory(tx *gorm.DB, param model.UserParam, limit int) ([]*entity.ExpHistory, error)
	GetByContentAndUser(tx *gorm.DB, contentID, userID uuid.UUID, reason string) (*entity.ExpHistory, error)
	GetRecentHistory(tx *gorm.DB, userID uuid.UUID, limit int) ([]*entity.ExpHistory, error)
}

type ExpHistoryRepository struct {
	db *gorm.DB
}

func NewExpHistoryRepository(db *gorm.DB) IExpHistoryRepository {
	return &ExpHistoryRepository{db: db}
}

func (r *ExpHistoryRepository) CreateExpHistory(tx *gorm.DB, history *entity.ExpHistory) error {
	err := tx.Create(history).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ExpHistoryRepository) GetExpHistory(tx *gorm.DB, param model.UserParam, limit int) ([]*entity.ExpHistory, error) {
	var history []*entity.ExpHistory
	err := tx.Where(&param).Order("created_at DESC").Limit(limit).Find(&history).Error
	if err != nil {
		return nil, err
	}
	return history, nil
}

func (r *ExpHistoryRepository) GetByContentAndUser(tx *gorm.DB, contentID, userID uuid.UUID, reason string) (*entity.ExpHistory, error) {
	var history entity.ExpHistory
	err := tx.Where("content_id = ? AND elearning_user_id = ? AND reason = ?", contentID, userID, reason).
		First(&history).Error
	if err != nil {
		return nil, err
	}
	return &history, nil
}

func (r *ExpHistoryRepository) GetRecentHistory(tx *gorm.DB, userID uuid.UUID, limit int) ([]*entity.ExpHistory, error) {
	var histories []*entity.ExpHistory
	err := tx.Where("elearning_user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&histories).Error
	return histories, err
}
