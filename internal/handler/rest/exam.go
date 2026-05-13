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

func (r *Rest) CreateExam(c *gin.Context) {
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

	var param model.CreateExamRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Exam.CreateExam(teacherID, courseID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "exam created successfully", result)
}

func (r *Rest) AddQuestionToExam(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	examIDStr := c.Param("examID")
	examID, err := uuid.Parse(examIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid exam ID", err)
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

	result, err := r.service.Exam.AddQuestionToExam(teacherID, examID, file, param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "question added to exam successfully", result)
}

func (r *Rest) UpdateExam(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	examIDStr := c.Param("examID")
	examID, err := uuid.Parse(examIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid exam ID", err)
		return
	}

	var req model.UpdateExamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Exam.UpdateExam(teacherID, examID, &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam updated successfully", result)
}

func (r *Rest) DeleteExam(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	examIDStr := c.Param("examID")
	examID, err := uuid.Parse(examIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid exam ID", err)
		return
	}

	err = r.service.Exam.DeleteExam(teacherID, examID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam deleted successfully", nil)
}

func (r *Rest) ViewExamResults(c *gin.Context) {
	var teacherID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			teacherID = u.ElearningUserID
		}
	}

	examIDStr := c.Param("examID")
	examID, err := uuid.Parse(examIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid exam ID", err)
		return
	}

	result, err := r.service.Exam.ViewExamResults(teacherID, examID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam results retrieved successfully", result)
}

func (r *Rest) AccessExam(c *gin.Context) {
	var studentID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			studentID = u.ElearningUserID
		}
	}

	var param model.AccessExamRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Exam.AccessExam(studentID, param.ExamCode)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam accessed successfully", result)
}

func (r *Rest) StartExamAttempt(c *gin.Context) {
	var studentID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			studentID = u.ElearningUserID
		}
	}

	examIDStr := c.Param("examID")
	examID, err := uuid.Parse(examIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid exam ID", err)
		return
	}

	result, err := r.service.Exam.StartExamAttempt(studentID, examID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam started successfully", result)
}

func (r *Rest) SubmitExamAnswer(c *gin.Context) {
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

	var param model.SubmitExamAnswerRequest
	if err := c.ShouldBindJSON(&param); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	result, err := r.service.Exam.SubmitExamAnswer(studentID, attemptID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam answer submitted successfully", result)
}

func (r *Rest) ResumeExam(c *gin.Context) {
	var studentID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			studentID = u.ElearningUserID
		}
	}

	examIDStr := c.Param("examID")
	examID, err := uuid.Parse(examIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid exam ID", err)
		return
	}

	result, err := r.service.Exam.ResumeExam(studentID, examID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam resumed successfully", result)
}

func (r *Rest) SubmitExamFinal(c *gin.Context) {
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

	result, err := r.service.Exam.SubmitExamFinal(studentID, attemptID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam submitted successfully", result)
}

func (r *Rest) ViewExamResult(c *gin.Context) {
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

	result, err := r.service.Exam.ViewExamResult(studentID, attemptID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam result retrieved successfully", result)
}

func (r *Rest) GetMyExamAttempts(c *gin.Context) {
	var studentID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			studentID = u.ElearningUserID
		}
	}

	result, err := r.service.Exam.GetMyExamAttempts(studentID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam attempts retrieved successfully", result)
}

func (r *Rest) RecordTabSwitch(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	attemptID, err := uuid.Parse(c.Param("attemptID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid attempt ID", err)
		return
	}

	result, err := r.service.Exam.RecordTabSwitch(userID, attemptID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "tab switch recorded", result)
}

func (r *Rest) GetExamDashboard(c *gin.Context) {
	examID, err := uuid.Parse(c.Param("examID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid exam ID", err)
		return
	}

	limit, err := helper.ParseLeaderboardLimit(c.Query("limit"))
	if err != nil {
		response.HandleError(c, err)
		return
	}

	result, err := r.service.Exam.GetExamDashboard(examID, limit)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam dashboard retrieved successfully", result)
}

func (r *Rest) GetUpcomingExam(c *gin.Context) {
	result, err := r.service.Exam.GetUpcomingExam()
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "upcoming exam retrieved successfully", result)
}

func (r *Rest) GetCourseExam(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	courseIDStr := c.Param("courseID")
	courseID, err := uuid.Parse(courseIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid course ID", err)
		return
	}

	result, err := r.service.Exam.GetCourseExam(userID, courseID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "course exam retrieved successfully", result)
}

func (r *Rest) GetExamDetailsForTeacher(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	examIDStr := c.Param("examID")
	examID, err := uuid.Parse(examIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid exam ID", err)
		return
	}

	result, err := r.service.Exam.GetExamDetailsForTeacher(userID, examID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam details retrieved successfully", result)
}

func (r *Rest) GetAllExams(c *gin.Context) {
	result, err := r.service.Exam.GetAllExams()
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "all exams retrieved successfully", result)
}

func (r *Rest) GetDisqualifiedParticipants(c *gin.Context) {
	examID, err := uuid.Parse(c.Param("examID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid exam ID", err)
		return
	}

	result, err := r.service.Exam.GetDisqualifiedParticipants(examID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "disqualified participants retrieved successfully", result)
}

func (r *Rest) GetCheatingReport(c *gin.Context) {
	examID, err := uuid.Parse(c.Param("examID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid exam ID", err)
		return
	}

	result, err := r.service.Exam.GetCheatingReport(examID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "cheating report retrieved successfully", result)
}

func (r *Rest) GetExamParticipants(c *gin.Context) {
	examID, err := uuid.Parse(c.Param("examID"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid exam ID", err)
		return
	}

	result, err := r.service.Exam.GetExamParticipants(examID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "exam participants retrieved successfully", result)
}

func (r *Rest) ClearAnswerExam(c *gin.Context) {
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

	result, err := r.service.Exam.ClearAnswerExam(studentID, attemptID, questionID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "answer cleared successfully", result)
}
