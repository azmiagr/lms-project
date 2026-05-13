package rest

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (r *Rest) CreateContent(c *gin.Context) {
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

	var param model.CreateContentRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Content.CreateContent(teacherID, topicID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "content created successfully", result)
}

func (r *Rest) AddTextBlock(c *gin.Context) {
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

	var param model.AddTextBlockRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Content.AddTextBlock(teacherID, contentID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "text block added successfully", result)
}

func (r *Rest) AddMediaBlock(c *gin.Context) {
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

	var param model.AddMediaBlockRequest
	if err := c.ShouldBind(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	file, _ := c.FormFile("file")

	result, err := r.service.Content.AddMediaBlock(teacherID, contentID, file, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "media block added successfully", result)
}

func (r *Rest) AddQuizBlock(c *gin.Context) {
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

	var param model.AddQuizBlockRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Content.AddQuizBlock(teacherID, contentID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "quiz block added successfully", result)
}

func (r *Rest) UpdateContent(c *gin.Context) {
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
	var param model.UpdateContentRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}
	result, err := r.service.Content.UpdateContent(teacherID, contentID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "content updated successfully", result)
}

func (r *Rest) DeleteContent(c *gin.Context) {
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
	err = r.service.Content.DeleteContent(teacherID, contentID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "content deleted successfully", nil)
}

func (r *Rest) ReorderBlocks(c *gin.Context) {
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
	var param model.ReorderBlocksRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}
	result, err := r.service.Content.ReorderBlocks(teacherID, contentID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "content blocks reordered successfully", result)
}

func (r *Rest) ReorderContents(c *gin.Context) {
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

	var param model.ReorderContentsRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Content.ReorderContents(teacherID, topicID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "contents reordered successfully", result)
}

func (r *Rest) UpdateTextBlock(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}
	blockIDStr := c.Param("blockID")
	blockID, err := uuid.Parse(blockIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid block ID", err)
		return
	}
	var param model.UpdateTextBlockRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}
	result, err := r.service.Content.UpdateTextBlock(teacherID, blockID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "text block updated successfully", result)
}

func (r *Rest) UpdateMediaBlock(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}
	blockIDStr := c.Param("blockID")
	blockID, err := uuid.Parse(blockIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid block ID", err)
		return
	}
	var param model.UpdateMediaBlockRequest
	if err := c.ShouldBind(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}
	file, _ := c.FormFile("file")
	result, err := r.service.Content.UpdateMediaBlock(teacherID, blockID, file, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "media block updated successfully", result)
}

func (r *Rest) UpdateQuizBlock(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}
	blockIDStr := c.Param("blockID")
	blockID, err := uuid.Parse(blockIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid block ID", err)
		return
	}
	var param model.UpdateQuizBlockRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}
	result, err := r.service.Content.UpdateQuizBlock(teacherID, blockID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "quiz block updated successfully", result)
}

func (r *Rest) DeleteBlock(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}
	blockIDStr := c.Param("blockID")
	blockID, err := uuid.Parse(blockIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid block ID", err)
		return
	}
	err = r.service.Content.DeleteBlock(teacherID, blockID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "block deleted successfully", nil)
}

func (r *Rest) GetContentDetails(c *gin.Context) {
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
	result, err := r.service.Content.GetContentDetails(teacherID, contentID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "content details retrieved successfully", result)
}

func (r *Rest) AddQuestionToQuizBlock(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}
	blockIDStr := c.Param("blockID")
	blockID, err := uuid.Parse(blockIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid block ID", err)
		return
	}
	var param model.AddQuestionRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}
	result, err := r.service.Content.AddQuestionToQuizBlock(teacherID, blockID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "question added to quiz block successfully", result)
}

func (r *Rest) MarkContentComplete(c *gin.Context) {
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
	result, err := r.service.Content.MarkContentComplete(studentID, contentID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "content marked as complete successfully", result)
}

func (r *Rest) MarkContentIncomplete(c *gin.Context) {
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
	result, err := r.service.Content.MarkContentIncomplete(studentID, contentID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "content marked as incomplete successfully", result)
}

func (r *Rest) GetQuizDetails(c *gin.Context) {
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
	result, err := r.service.Content.GetQuizDetails(teacherID, contentID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "quiz details retrieved successfully", result)
}

func (r *Rest) CheckQuizAnswer(c *gin.Context) {
	var param model.CheckAnswerRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Content.CheckQuizAnswer(&param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "answer checked successfully", result)
}

func (r *Rest) ResumeQuiz(c *gin.Context) {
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

	result, err := r.service.Quiz.ResumeQuiz(studentID, contentID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "quiz resumed successfully", result)
}

func (r *Rest) GetContentDetailsForTeacher(c *gin.Context) {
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

	result, err := r.service.Content.GetContentDetailsForTeacher(contentID, teacherID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "content details retrieved successfully", result)
}
