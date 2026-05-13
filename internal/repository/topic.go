package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ITopicRepository interface {
	CreateTopic(tx *gorm.DB, topic *entity.Topic) error
	GetNextSequence(tx *gorm.DB, courseID uuid.UUID) (int, error)
	GetTopicByCourseID(tx *gorm.DB, courseID uuid.UUID) ([]*entity.Topic, error)
	GetTopic(tx *gorm.DB, param model.TopicParam) (*entity.Topic, error)
	UpdateTopic(tx *gorm.DB, topic *entity.Topic) error
	DeleteTopic(tx *gorm.DB, topicID uuid.UUID) error
	UpdateTopicSequence(tx *gorm.DB, topicID uuid.UUID, sequence int) error
	GetTopicsWithContents(tx *gorm.DB, courseID uuid.UUID) ([]*entity.Topic, error)
}

type TopicRepository struct {
	db *gorm.DB
}

func NewTopicRepository(db *gorm.DB) ITopicRepository {
	return &TopicRepository{db: db}
}

func (r *TopicRepository) CreateTopic(tx *gorm.DB, topic *entity.Topic) error {
	err := tx.Create(topic).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *TopicRepository) GetNextSequence(tx *gorm.DB, courseID uuid.UUID) (int, error) {
	var maxSeq int
	err := tx.Model(&entity.Topic{}).
		Where("course_id = ?", courseID).
		Select("COALESCE(MAX(sequence), 0)").
		Scan(&maxSeq).
		Error
	if err != nil {
		return 0, err
	}

	return maxSeq + 1, nil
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

func (r *TopicRepository) GetTopic(tx *gorm.DB, param model.TopicParam) (*entity.Topic, error) {
	var topic entity.Topic
	err := tx.Where(&param).
		First(&topic).
		Error
	if err != nil {
		return nil, err
	}

	return &topic, nil
}

func (r *TopicRepository) UpdateTopic(tx *gorm.DB, topic *entity.Topic) error {
	err := tx.Save(topic).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *TopicRepository) DeleteTopic(tx *gorm.DB, topicID uuid.UUID) error {
	err := tx.Where("topic_id = ?", topicID).Delete(&entity.Topic{}).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *TopicRepository) UpdateTopicSequence(tx *gorm.DB, topicID uuid.UUID, sequence int) error {
	err := tx.Model(&entity.Topic{}).
		Where("topic_id = ?", topicID).
		Update("sequence", sequence).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *TopicRepository) GetTopicsWithContents(tx *gorm.DB, courseID uuid.UUID) ([]*entity.Topic, error) {
	var topics []*entity.Topic
	err := tx.Where("course_id = ?", courseID).
		Order("sequence ASC").
		Preload("Contents", func(db *gorm.DB) *gorm.DB {
			return db.Order("sequence ASC")
		}).
		Find(&topics).Error
	if err != nil {
		return nil, err
	}

	return topics, nil
}
