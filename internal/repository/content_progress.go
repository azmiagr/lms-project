package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IContentProgressRepository interface {
	GetCompletedContentIDs(tx *gorm.DB, userID uuid.UUID, contentIDs []uuid.UUID) ([]uuid.UUID, error)
	IsContentCompleted(tx *gorm.DB, userID, contentID uuid.UUID) (bool, error)
	MarkContentComplete(tx *gorm.DB, userID, contentID uuid.UUID) error
	MarkContentIncomplete(tx *gorm.DB, userID, contentID uuid.UUID) error
	GetContentProgress(tx *gorm.DB, userID, contentID uuid.UUID) (*entity.ContentProgress, error)
}

type ContentProgressRepository struct {
	db *gorm.DB
}

func NewContentProgressRepository(db *gorm.DB) IContentProgressRepository {
	return &ContentProgressRepository{db: db}
}

func (r *ContentProgressRepository) GetCompletedContentIDs(tx *gorm.DB, userID uuid.UUID, contentIDs []uuid.UUID) ([]uuid.UUID, error) {
	var completedIDs []uuid.UUID
	err := tx.Table("content_progresses").
		Select("content_id").
		Where("elearning_user_id = ? AND content_id IN ? AND is_completed = ?", userID, contentIDs, true).
		Pluck("content_id", &completedIDs).Error
	if err != nil {
		return nil, err
	}
	return completedIDs, nil
}

func (r *ContentProgressRepository) IsContentCompleted(tx *gorm.DB, userID, contentID uuid.UUID) (bool, error) {
	var count int64
	err := tx.Table("content_progresses").
		Where("elearning_user_id = ? AND content_id = ? AND is_completed = ?", userID, contentID, true).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *ContentProgressRepository) MarkContentComplete(tx *gorm.DB, userID, contentID uuid.UUID) error {
	now := time.Now()

	// Try to find existing record
	var progress entity.ContentProgress
	err := tx.Where("elearning_user_id = ? AND content_id = ?", userID, contentID).
		First(&progress).Error

	if err == gorm.ErrRecordNotFound {
		progress = entity.ContentProgress{
			ProgressID:      uuid.New(),
			ElearningUserID: userID,
			ContentID:       contentID,
			IsCompleted:     true,
			CompletedAt:     &now,
		}
		return tx.Create(&progress).Error
	}

	if err != nil {
		return err
	}

	progress.IsCompleted = true
	progress.CompletedAt = &now

	err = tx.Save(&progress).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ContentProgressRepository) MarkContentIncomplete(tx *gorm.DB, userID, contentID uuid.UUID) error {
	err := tx.Model(&entity.ContentProgress{}).
		Where("elearning_user_id = ? AND content_id = ?", userID, contentID).
		Updates(map[string]interface{}{
			"is_completed": false,
			"completed_at": nil,
		}).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ContentProgressRepository) GetContentProgress(tx *gorm.DB, userID, contentID uuid.UUID) (*entity.ContentProgress, error) {
	var progress entity.ContentProgress
	err := tx.Where("elearning_user_id = ? AND content_id = ?", userID, contentID).
		First(&progress).Error
	if err != nil {
		return nil, err
	}
	return &progress, nil
}
