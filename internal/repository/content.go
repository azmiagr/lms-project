package repository

import (
	"stuudi/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IContentRepository interface {
	GetContentByTopicID(tx *gorm.DB, topicID uuid.UUID) ([]*entity.Content, error)
	GetCompletedContentIDs(tx *gorm.DB, userID uuid.UUID, contentIDs []uuid.UUID) ([]uuid.UUID, error)
}

type ContentRepository struct {
	db *gorm.DB
}

func NewContentRepository(db *gorm.DB) IContentRepository {
	return &ContentRepository{db: db}
}

func (r *ContentRepository) GetContentByTopicID(tx *gorm.DB, topicID uuid.UUID) ([]*entity.Content, error) {
	var contents []*entity.Content
	err := tx.Where("topic_id = ?", topicID).
		Order("sequence ASC").
		Find(&contents).
		Error
	if err != nil {
		return nil, err
	}

	return contents, nil
}

func (r *ContentRepository) GetCompletedContentIDs(tx *gorm.DB, userID uuid.UUID, contentIDs []uuid.UUID) ([]uuid.UUID, error) {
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
