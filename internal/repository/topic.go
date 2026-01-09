package repository

import (
	"stuudi/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ITopicRepository interface {
	GetTopicByCourseID(tx *gorm.DB, courseID uuid.UUID) ([]*entity.Topic, error)
}

type TopicRepository struct {
	db *gorm.DB
}

func NewTopicRepository(db *gorm.DB) ITopicRepository {
	return &TopicRepository{db: db}
}

func (r *TopicRepository) GetTopicByCourseID(tx *gorm.DB, courseID uuid.UUID) ([]*entity.Topic, error) {
	var topics []*entity.Topic
	err := tx.Where("course_id = ?", courseID).
		Order("sequence ASC").
		Find(&topics).
		Error
	if err != nil {
		return nil, err
	}

	return topics, nil
}
