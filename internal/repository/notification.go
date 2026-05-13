package repository

import (
	"fmt"
	"github.com/azmiagr/lms-project/entity"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type INotificationRepository interface {
	CreateNotification(tx *gorm.DB, notification *entity.Notification) error
	CreateBulkNotification(tx *gorm.DB, notifications []*entity.Notification) error
	GetUserNotifications(tx *gorm.DB, elearningUserID uuid.UUID, limit, offset int) ([]*entity.Notification, int, error)
	GetUnreadCount(tx *gorm.DB, elearningUserID uuid.UUID) (int, error)
	MarkAsRead(tx *gorm.DB, notificationID uuid.UUID) error
	MarkAllAsRead(tx *gorm.DB, elearningUserID uuid.UUID) error
	CheckExamReminderSent(tx *gorm.DB, examID, userID uuid.UUID, daysUntil int) (bool, error)
	DeleteNotification(tx *gorm.DB, notificationID uuid.UUID, elearningUserID uuid.UUID) error
	DeleteAllNotification(tx *gorm.DB, elearningUserID uuid.UUID) error
}

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) INotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) CreateNotification(tx *gorm.DB, notification *entity.Notification) error {
	err := tx.Create(notification).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *NotificationRepository) CreateBulkNotification(tx *gorm.DB, notifications []*entity.Notification) error {
	err := tx.Create(&notifications).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *NotificationRepository) GetUserNotifications(tx *gorm.DB, elearningUserID uuid.UUID, limit, offset int) ([]*entity.Notification, int, error) {
	var notifications []*entity.Notification
	var total int64

	err := tx.Model(&entity.Notification{}).
		Where("elearning_user_id = ?", elearningUserID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = tx.Where("elearning_user_id = ?", elearningUserID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&notifications).Error

	return notifications, int(total), err
}

func (r *NotificationRepository) GetUnreadCount(tx *gorm.DB, elearningUserID uuid.UUID) (int, error) {
	var count int64
	err := tx.Model(&entity.Notification{}).
		Where("elearning_user_id = ? AND is_read = false", elearningUserID).
		Count(&count).Error
	if err != nil {
		return 0, err
	}

	return int(count), nil
}

func (r *NotificationRepository) MarkAsRead(tx *gorm.DB, notificationID uuid.UUID) error {
	err := tx.Model(&entity.Notification{}).
		Where("notification_id = ?", notificationID).
		Update("is_read", true).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *NotificationRepository) MarkAllAsRead(tx *gorm.DB, elearningUserID uuid.UUID) error {
	err := tx.Model(&entity.Notification{}).
		Where("elearning_user_id = ? AND is_read = false", elearningUserID).
		Update("is_read", true).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *NotificationRepository) CheckExamReminderSent(tx *gorm.DB, examID, userID uuid.UUID, daysUntil int) (bool, error) {
	var count int64
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.AddDate(0, 0, 1)

	var message string
	if daysUntil == 0 {
		message = "%is happening today!%"
	} else {
		message = fmt.Sprintf("%%is in %d days%%", daysUntil)
	}

	err := tx.Model(&entity.Notification{}).
		Where("elearning_user_id = ?", userID).
		Where("references_id = ?", examID).
		Where("type = ?", "exam_reminder").
		Where("message LIKE ?", message).
		Where("created_at >= ? AND created_at < ?", today, tomorrow).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *NotificationRepository) DeleteNotification(tx *gorm.DB, notificationID uuid.UUID, elearningUserID uuid.UUID) error {
	err := tx.Where("notification_id = ? AND elearning_user_id = ?", notificationID, elearningUserID).Delete(&entity.Notification{}).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *NotificationRepository) DeleteAllNotification(tx *gorm.DB, elearningUserID uuid.UUID) error {
	err := tx.Where("elearning_user_id = ?", elearningUserID).Delete(&entity.Notification{}).Error
	if err != nil {
		return err
	}
	return nil
}
