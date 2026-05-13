package rest

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (r *Rest) CreateTopic(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	courseIDStr := c.Param("courseID")
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid course ID", err)
		return
	}

	var param model.CreateTopicRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Topic.CreateTopic(teacherID, courseID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "topic created successfully", result)
}

func (r *Rest) UpdateTopic(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	topicIDStr := c.Param("topicID")
	topicID, err := uuid.Parse(topicIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid topic ID", err)
		return
	}

	var param model.UpdateTopicRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Topic.UpdateTopic(teacherID, topicID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "topic updated successfully", result)
}

func (r *Rest) DeleteTopic(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	topicIDStr := c.Param("topicID")
	topicID, err := uuid.Parse(topicIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid topic ID", err)
		return
	}

	err = r.service.Topic.DeleteTopic(teacherID, topicID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "topic deleted successfully", nil)
}

func (r *Rest) ReorderTopics(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	courseIDStr := c.Param("courseID")
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid course ID", err)
		return
	}

	var param model.ReorderTopicsRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	err = r.service.Topic.ReorderTopics(teacherID, courseID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "topics reordered successfully", nil)
}

func (r *Rest) GetCourseTopics(c *gin.Context) {
	var studentID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			studentID = u.ElearningUserID
		}
	}

	courseIDStr := c.Param("courseID")
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid course ID", err)
		return
	}

	result, err := r.service.Topic.GetCourseTopics(studentID, courseID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "topics retrieved successfully", result)
}
