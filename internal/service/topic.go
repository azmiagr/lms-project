package service

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	apperrors "github.com/azmiagr/lms-project/pkg/errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ITopicService interface {
	CreateTopic(teacherID, courseID uuid.UUID, param *model.CreateTopicRequest) (*model.CreateTopicResponse, error)
	UpdateTopic(teacherID, topicID uuid.UUID, param *model.UpdateTopicRequest) (*model.UpdateTopicResponse, error)
	DeleteTopic(teacherID, topicID uuid.UUID) error
	ReorderTopics(teacherID, courseID uuid.UUID, param *model.ReorderTopicsRequest) error
	GetCourseTopics(studentID, courseID uuid.UUID) (*model.GetTopicsResponse, error)
}

type TopicService struct {
	db                  *gorm.DB
	topicRepo           repository.ITopicRepository
	courseRepo          repository.ICourseRepository
	contentProgressRepo repository.IContentProgressRepository
	blockContentRepo    repository.IContentBlockRepository
	notifService        INotificationService
}

func NewTopicService(topicRepository repository.ITopicRepository, courseRepository repository.ICourseRepository, contentProgressRepository repository.IContentProgressRepository, blockContentRepository repository.IContentBlockRepository, notifService INotificationService) ITopicService {
	return &TopicService{
		db:                  mariadb.Connection,
		topicRepo:           topicRepository,
		courseRepo:          courseRepository,
		contentProgressRepo: contentProgressRepository,
		blockContentRepo:    blockContentRepository,
		notifService:        notifService,
	}
}

func (s *TopicService) CreateTopic(teacherID, courseID uuid.UUID, param *model.CreateTopicRequest) (*model.CreateTopicResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, courseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check user teaching status")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("user is not teaching this course")
	}

	sequence, err := s.topicRepo.GetNextSequence(tx, courseID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get next sequence")
	}

	topic := &entity.Topic{
		TopicID:     uuid.New(),
		CourseID:    courseID,
		Name:        param.Title,
		Description: param.Description,
		Sequence:    sequence,
	}

	err = s.topicRepo.CreateTopic(tx, topic)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create topic")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	go func() {
		_ = s.notifService.NotifyNewTopic(topic.TopicID, topic.CourseID, param.Title)
	}()

	return &model.CreateTopicResponse{
		TopicID:     topic.TopicID,
		Title:       topic.Name,
		Description: topic.Description,
		Sequence:    topic.Sequence,
		CreatedAt:   topic.CreatedAt,
	}, nil
}

func (s *TopicService) UpdateTopic(teacherID, topicID uuid.UUID, param *model.UpdateTopicRequest) (*model.UpdateTopicResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: topicID})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("topic not found")
		}
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	if param.Title == nil && param.Description == nil {
		return nil, apperrors.BadRequest("at least one field must be provided for update")
	}

	if param.Title != nil {
		topic.Name = *param.Title
	}
	if param.Description != nil {
		topic.Description = *param.Description
	}

	err = s.topicRepo.UpdateTopic(tx, topic)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update topic")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.UpdateTopicResponse{
		TopicID:     topic.TopicID,
		Title:       topic.Name,
		Description: topic.Description,
		Sequence:    topic.Sequence,
		UpdatedAt:   time.Now(),
	}, nil
}

func (s *TopicService) DeleteTopic(teacherID, topicID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: topicID})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("topic not found")
		}
		return apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return apperrors.Forbidden("you are not teaching this course")
	}

	err = s.topicRepo.DeleteTopic(tx, topicID)
	if err != nil {
		return apperrors.InternalServer("failed to delete topic")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *TopicService) ReorderTopics(teacherID, courseID uuid.UUID, param *model.ReorderTopicsRequest) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, courseID, teacherID)
	if err != nil {
		return apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return apperrors.Forbidden("you are not teaching this course")
	}

	for _, order := range param.TopicOrders {
		err = s.topicRepo.UpdateTopicSequence(tx, order.TopicID, order.Sequence)
		if err != nil {
			return apperrors.InternalServer("failed to update topic sequence")
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *TopicService) GetCourseTopics(studentID, courseID uuid.UUID) (*model.GetTopicsResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	IsEnrolled, err := s.courseRepo.IsUserEnrolled(tx, courseID, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check enrollment status")
	}

	if !IsEnrolled {
		return nil, apperrors.Forbidden("user is not enrolled in this course")
	}

	course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
		CourseID: courseID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("course not found")
		}
		return nil, apperrors.InternalServer("failed to get course")
	}

	topics, err := s.topicRepo.GetTopicsWithContents(tx, course.CourseID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topics")
	}

	var allContentsIDs []uuid.UUID
	for _, topic := range topics {
		for _, content := range topic.Contents {
			allContentsIDs = append(allContentsIDs, content.ContentID)
		}
	}

	completedContentIDs, err := s.contentProgressRepo.GetCompletedContentIDs(tx, studentID, allContentsIDs)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get completed content IDs")
	}

	completedMap := make(map[uuid.UUID]bool)
	for _, contentID := range completedContentIDs {
		completedMap[contentID] = true
	}

	var topicsWithContents []model.TopicWithContents
	for _, topic := range topics {
		var contentSummaries []model.ContentSummary
		completedCount := 0

		for _, content := range topic.Contents {
			blockCount, _ := s.blockContentRepo.CountBlocksByContentID(tx, content.ContentID)

			isCompleted := completedMap[content.ContentID]
			if isCompleted {
				completedCount++
			}

			contentSummaries = append(contentSummaries, model.ContentSummary{
				ContentID:   content.ContentID,
				Title:       content.Title,
				Type:        content.Type,
				Sequence:    content.Sequence,
				TotalBlocks: int(blockCount),
				IsCompleted: isCompleted,
			})
		}

		topicsWithContents = append(topicsWithContents, model.TopicWithContents{
			TopicID:           topic.TopicID,
			Title:             topic.Name,
			Description:       topic.Description,
			Sequence:          topic.Sequence,
			TotalContents:     len(topic.Contents),
			CompletedContents: completedCount,
			IsCompleted:       completedCount == len(topic.Contents) && len(topic.Contents) > 0,
			Contents:          contentSummaries,
		})

	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.GetTopicsResponse{
		CourseID:   course.CourseID,
		CourseName: course.Name,
		Topics:     topicsWithContents,
	}, nil
}
