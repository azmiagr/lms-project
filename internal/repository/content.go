package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IContentRepository interface {
	CreateContent(tx *gorm.DB, content *entity.Content) error
	GetContent(tx *gorm.DB, param model.ContentParam) (*entity.Content, error)
	GetContentByTopicID(tx *gorm.DB, topicID uuid.UUID) ([]*entity.Content, error)
	GetCompletedContentIDs(tx *gorm.DB, userID uuid.UUID, contentIDs []uuid.UUID) ([]uuid.UUID, error)
	GetNextSequence(tx *gorm.DB, topicID uuid.UUID) (int, error)
	UpdateContent(tx *gorm.DB, content *entity.Content) error
	DeleteContent(tx *gorm.DB, contentID uuid.UUID) error
	UpdateContentSequence(tx *gorm.DB, contentID uuid.UUID, sequence int) error
	GetQuizConfig(tx *gorm.DB, contentID uuid.UUID) (*entity.QuizConfiguration, error)
}

type ContentRepository struct {
	db *gorm.DB
}

func NewContentRepository(db *gorm.DB) IContentRepository {
	return &ContentRepository{db: db}
}

func (r *ContentRepository) CreateContent(tx *gorm.DB, content *entity.Content) error {
	err := tx.Create(content).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ContentRepository) GetContent(tx *gorm.DB, param model.ContentParam) (*entity.Content, error) {
	var content entity.Content
	err := tx.Where(&param).
		First(&content).
		Error
	if err != nil {
		return nil, err
	}

	return &content, nil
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

func (r *ContentRepository) GetNextSequence(tx *gorm.DB, topicID uuid.UUID) (int, error) {
	var maxSeq int
	err := tx.Model(&entity.Content{}).
		Where("topic_id = ?", topicID).
		Select("COALESCE(MAX(sequence), 0)").
		Scan(&maxSeq).
		Error
	if err != nil {
		return 0, err
	}

	return maxSeq + 1, nil
}

func (r *ContentRepository) UpdateContent(tx *gorm.DB, content *entity.Content) error {
	err := tx.Save(content).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ContentRepository) DeleteContent(tx *gorm.DB, contentID uuid.UUID) error {
	err := tx.Where("content_id = ?", contentID).Delete(&entity.Content{}).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ContentRepository) UpdateContentSequence(tx *gorm.DB, contentID uuid.UUID, sequence int) error {
	err := tx.Model(&entity.Content{}).
		Where("content_id = ?", contentID).
		Update("sequence", sequence).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ContentRepository) GetQuizConfig(tx *gorm.DB, contentID uuid.UUID) (*entity.QuizConfiguration, error) {
	var config entity.QuizConfiguration
	err := tx.Where("content_id = ?", contentID).First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}
