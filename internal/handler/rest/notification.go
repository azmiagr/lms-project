package rest

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/pkg/response"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (r *Rest) GetMyNotifications(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	result, err := r.service.Notification.GetMyNotifications(userID, page, perPage)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get my notifications", result)
}

func (r *Rest) GetUnreadCount(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	count, err := r.service.Notification.GetUnreadCount(userID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "unread count retrieved successfully", map[string]int{
		"unread_count": count,
	})
}
func (r *Rest) MarkNotificationAsRead(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	notificationIDStr := c.Param("notificationID")
	notificationID, err := uuid.Parse(notificationIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid notification id", err)
		return
	}

	err = r.service.Notification.MarkAsRead(userID, notificationID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "notification marked as read", nil)
}
func (r *Rest) MarkAllNotificationsAsRead(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	err := r.service.Notification.MarkAllAsRead(userID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "all notifications marked as read", nil)
}

func (r *Rest) DeleteNotification(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	notificationIDStr := c.Param("notificationID")
	notificationID, err := uuid.Parse(notificationIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid notification id", err)
		return
	}

	err = r.service.Notification.DeleteNotification(userID, notificationID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "notification deleted successfully", nil)
}

func (r *Rest) DeleteAllNotification(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	err := r.service.Notification.DeleteAllNotification(userID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "all notifications deleted successfully", nil)
}
