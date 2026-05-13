package rest

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/helper"
	"github.com/azmiagr/lms-project/pkg/response"
	"github.com/azmiagr/lms-project/pkg/validator"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (r *Rest) ConfigureQuiz(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	contentIDStr := c.Param("contentID")
	contentID, err := uuid.Parse(contentIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid content ID", err)
		return
	}

	var param model.ConfigureQuizRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Quiz.ConfigureQuiz(teacherID, contentID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "quiz configuration saved successfully", result)
}

func (r *Rest) GetQuizConfiguration(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	contentIDStr := c.Param("contentID")
	contentID, err := uuid.Parse(contentIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid content ID", err)
		return
	}

	result, err := r.service.Quiz.GetQuizConfiguration(teacherID, contentID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "quiz configuration retrieved successfully", result)
}

func (r *Rest) AddQuestionToQuiz(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	contentIDStr := c.Param("contentID")
	contentID, err := uuid.Parse(contentIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid content ID", err)
		return
	}

	var form model.AddQuestionMultipartRequest
	if err := c.ShouldBind(&form); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	file, _ := c.FormFile("image")
	if file != nil {
		if err := validator.ValidateImageFile(file, 1); err != nil {
			response.Error(c, http.StatusBadRequest, "invalid request body", err)
			return
		}
	}

	param, err := helper.BuildAddQuestionRequestFromMultipart(form)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Quiz.AddQuestionToQuiz(teacherID, contentID, file, param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "question added to quiz successfully", result)
}

func (r *Rest) UpdateQuestion(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}
	questionIDStr := c.Param("questionID")
	questionID, err := uuid.Parse(questionIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid question ID", err)
		return
	}
	var form model.UpdateQuestionMultipartRequest
	if err := c.ShouldBind(&form); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	file, _ := c.FormFile("image")
	if file != nil {
		if err := validator.ValidateImageFile(file, 1); err != nil {
			response.Error(c, http.StatusBadRequest, "invalid request body", err)
			return
		}
	}

	param, err := helper.BuildUpdateQuestionRequestFromMultipart(form)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Quiz.UpdateQuestion(teacherID, questionID, file, form.RemoveImage, param)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "question updated successfully", result)
}

func (r *Rest) DeleteQuestion(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}
	questionIDStr := c.Param("questionID")
	questionID, err := uuid.Parse(questionIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid question ID", err)
		return
	}
	err = r.service.Quiz.DeleteQuestion(teacherID, questionID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "question deleted successfully", nil)
}

func (r *Rest) GetQuizResults(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}
	contentIDStr := c.Param("contentID")
	contentID, err := uuid.Parse(contentIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid content ID", err)
		return
	}
	result, err := r.service.Quiz.GetQuizResults(teacherID, contentID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "quiz results retrieved successfully", result)
}

func (r *Rest) StartQuiz(c *gin.Context) {
	var studentID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			studentID = u.ElearningUserID
		}
	}

	contentIDStr := c.Param("contentID")
	contentID, err := uuid.Parse(contentIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid content ID", err)
		return
	}
	result, err := r.service.Quiz.StartQuiz(studentID, contentID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "quiz started successfully", result)
}

func (r *Rest) SubmitAnswer(c *gin.Context) {
	var studentID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			studentID = u.ElearningUserID
		}
	}

	attemptIDStr := c.Param("attemptID")
	attemptID, err := uuid.Parse(attemptIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid attempt ID", err)
		return
	}

	var param model.SubmitAnswerRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Quiz.SubmitAnswer(studentID, attemptID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "answer submitted successfully", result)
}

func (r *Rest) SubmitQuiz(c *gin.Context) {
	var studentID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			studentID = u.ElearningUserID
		}
	}

	attemptIDStr := c.Param("attemptID")
	attemptID, err := uuid.Parse(attemptIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid attempt ID", err)
		return
	}

	result, err := r.service.Quiz.SubmitQuiz(studentID, attemptID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "quiz submitted successfully", result)
}

func (r *Rest) ViewQuizResult(c *gin.Context) {
	var studentID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			studentID = u.ElearningUserID
		}
	}

	attemptIDStr := c.Param("attemptID")
	attemptID, err := uuid.Parse(attemptIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid attempt ID", err)
		return
	}

	result, err := r.service.Quiz.ViewQuizResult(studentID, attemptID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "quiz result retrieved successfully", result)
}

func (r *Rest) GetMyQuizAttempts(c *gin.Context) {
	var studentID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			studentID = u.ElearningUserID
		}
	}

	result, err := r.service.Quiz.GetMyQuizAttempts(studentID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "quiz attempts retrieved successfully", result)
}

func (r *Rest) ClearAnswer(c *gin.Context) {
	var studentID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			studentID = u.ElearningUserID
		}
	}

	attemptIDStr := c.Param("attemptID")
	attemptID, err := uuid.Parse(attemptIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid attempt ID", err)
		return
	}

	questionIDStr := c.Param("questionID")
	questionID, err := uuid.Parse(questionIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid question ID", err)
		return
	}

	result, err := r.service.Quiz.ClearAnswer(studentID, attemptID, questionID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "answer cleared successfully", result)
}
