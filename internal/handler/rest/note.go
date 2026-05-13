package rest

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (r *Rest) CreateNote(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	topicID, err := uuid.Parse(c.Param("topicID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid topic ID", err)
		return
	}

	var req model.CreateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	result, err := r.service.Note.CreateNote(userID, topicID, &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "note created successfully", result)
}

func (r *Rest) GetTopicNotes(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	topicID, err := uuid.Parse(c.Param("topicID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid topic ID", err)
		return
	}

	result, err := r.service.Note.GetTopicNotes(userID, topicID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "notes retrieved successfully", result)
}

func (r *Rest) UpdateNote(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	noteID, err := uuid.Parse(c.Param("noteID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid note ID", err)
		return
	}

	var req model.UpdateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	result, err := r.service.Note.UpdateNote(userID, noteID, &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "note updated successfully", result)
}

func (r *Rest) DeleteNote(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	noteID, err := uuid.Parse(c.Param("noteID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid note ID", err)
		return
	}

	err = r.service.Note.DeleteNote(userID, noteID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "note deleted successfully", nil)
}
