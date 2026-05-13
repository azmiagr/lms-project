package service

import (
	"fmt"
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	apperrors "github.com/azmiagr/lms-project/pkg/errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type INotificationService interface {
	GetMyNotifications(elearningUserID uuid.UUID, page, perPage int) (*model.NotificationListResponse, error)
	NotifyNewTopic(topicID, courseID uuid.UUID, topicName string) error
	NotifyNewContent(contentID, courseID uuid.UUID, contentTitle, contentType string) error
	NotifyExamReminder(examID, courseID uuid.UUID, examTitle string, daysUntil int) error
	GetUnreadCount(userID uuid.UUID) (int, error)
	MarkAsRead(userID, notificationID uuid.UUID) error
	MarkAllAsRead(userID uuid.UUID) error
	DeleteNotification(userID, notificationID uuid.UUID) error
	DeleteAllNotification(userID uuid.UUID) error
}

type NotificationService struct {
	db         *gorm.DB
	notifRepo  repository.INotificationRepository
	courseRepo repository.ICourseRepository
}

func NewNotificationService(notifRepo repository.INotificationRepository, courseRepo repository.ICourseRepository) INotificationService {
	return &NotificationService{
		db:         mariadb.Connection,
		notifRepo:  notifRepo,
		courseRepo: courseRepo,
	}
}

func (s *NotificationService) NotifyNewTopic(topicID, courseID uuid.UUID, topicName string) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	students, _, err := s.courseRepo.GetCourseParticipants(tx, courseID, 0)
	if err != nil {
		return apperrors.InternalServer("failed to get enrolled students")
	}

	var notifications []*entity.Notification
	for _, student := range students {
		refType := "topic"
		notifications = append(notifications, &entity.Notification{
			NotificationID:  uuid.New(),
			ElearningUserID: student.ElearningUserID,
			Type:            "new_topic",
			Title:           "New Topic Added",
			Message:         fmt.Sprintf("New topic '%s' has been added to your course", topicName),
			ReferencesID:    &topicID,
			ReferencesType:  &refType,
			CourseID:        courseID,
			IsRead:          false,
		})
	}

	if len(notifications) > 0 {
		err = s.notifRepo.CreateBulkNotification(tx, notifications)
		if err != nil {
			return apperrors.InternalServer("failed to create notifications")
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *NotificationService) NotifyNewContent(contentID, courseID uuid.UUID, contentTitle, contentType string) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	students, _, err := s.courseRepo.GetCourseParticipants(tx, courseID, 0)
	if err != nil {
		return apperrors.InternalServer("failed to get enrolled students")
	}

	var notifications []*entity.Notification
	refType := "content"
	typeLabel := "materi"
	if contentType == "quiz" {
		typeLabel = "quiz"
	}

	for _, student := range students {
		notifications = append(notifications, &entity.Notification{
			NotificationID:  uuid.New(),
			ElearningUserID: student.ElearningUserID,
			Type:            "new_content",
			Title:           fmt.Sprintf("New %s Added", typeLabel),
			Message:         fmt.Sprintf("New %s '%s' is now available", typeLabel, contentTitle),
			ReferencesID:    &contentID,
			ReferencesType:  &refType,
			CourseID:        courseID,
			IsRead:          false,
		})
	}

	if len(notifications) > 0 {
		err = s.notifRepo.CreateBulkNotification(tx, notifications)
		if err != nil {
			return apperrors.InternalServer("failed to create notifications")
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *NotificationService) NotifyExamReminder(examID, courseID uuid.UUID, examTitle string, daysUntil int) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	students, _, err := s.courseRepo.GetCourseParticipants(tx, courseID, 0)
	if err != nil {
		return apperrors.InternalServer("failed to get enrolled students")
	}

	var notifications []*entity.Notification
	refType := "exam"

	var message string
	if daysUntil == 0 {
		message = fmt.Sprintf("Exam '%s' is happening today!", examTitle)
	} else {
		message = fmt.Sprintf("Exam '%s' is in %d days", examTitle, daysUntil)
	}

	for _, student := range students {
		alreadySent, err := s.notifRepo.CheckExamReminderSent(tx, examID, student.ElearningUserID, daysUntil)
		if err != nil {
			continue
		}

		if alreadySent {
			continue
		}

		notifications = append(notifications, &entity.Notification{
			NotificationID:  uuid.New(),
			ElearningUserID: student.ElearningUserID,
			Type:            "exam_reminder",
			Title:           "Exam Reminder",
			Message:         message,
			ReferencesID:    &examID,
			ReferencesType:  &refType,
			CourseID:        courseID,
			IsRead:          false,
		})
	}

	if len(notifications) > 0 {
		err = s.notifRepo.CreateBulkNotification(tx, notifications)
		if err != nil {
			return apperrors.InternalServer("failed to create notifications")
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *NotificationService) GetMyNotifications(elearningUserID uuid.UUID, page, perPage int) (*model.NotificationListResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	offset := (page - 1) * perPage
	notifications, total, err := s.notifRepo.GetUserNotifications(tx, elearningUserID, perPage, offset)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, apperrors.InternalServer("failed to get notifications")
	}

	var notificationList []model.NotificationItem
	for _, notification := range notifications {
		course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
			CourseID: notification.CourseID,
		})
		if err != nil {
			return nil, apperrors.InternalServer("failed to get course")
		}

		notificationList = append(notificationList, model.NotificationItem{
			NotificationID: notification.NotificationID,
			Type:           notification.Type,
			Title:          notification.Title,
			Message:        notification.Message,
			ReferenceID:    notification.ReferencesID,
			ReferenceType:  notification.ReferencesType,
			CourseID:       course.CourseID,
			CourseName:     course.Name,
			IsRead:         notification.IsRead,
			CreatedAt:      notification.CreatedAt,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.NotificationListResponse{
		Notifications: notificationList,
		Total:         total,
		Page:          page,
		PerPage:       perPage,
	}, nil
}

func (s *NotificationService) GetUnreadCount(userID uuid.UUID) (int, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	count, err := s.notifRepo.GetUnreadCount(tx, userID)
	if err != nil {
		return 0, apperrors.InternalServer("failed to get unread count")
	}

	err = tx.Commit().Error
	if err != nil {
		return 0, apperrors.InternalServer("failed to commit transaction")
	}

	return count, nil
}

func (s *NotificationService) MarkAsRead(userID, notificationID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	err := s.notifRepo.MarkAsRead(tx, notificationID)
	if err != nil {
		return apperrors.InternalServer("failed to mark as read")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *NotificationService) MarkAllAsRead(userID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	err := s.notifRepo.MarkAllAsRead(tx, userID)
	if err != nil {
		return apperrors.InternalServer("failed to mark all as read")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *NotificationService) DeleteNotification(userID, notificationID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	err := s.notifRepo.DeleteNotification(tx, notificationID, userID)
	if err != nil {
		return apperrors.InternalServer("failed to delete notification")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *NotificationService) DeleteAllNotification(userID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	err := s.notifRepo.DeleteAllNotification(tx, userID)
	if err != nil {
		return apperrors.InternalServer("failed to delete all notifications")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}
