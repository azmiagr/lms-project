package rest

import (
	"fmt"
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (r *Rest) RegisterElearningSendOTP(c *gin.Context) {
	var param model.SendOTPRequest
	err := c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	token, err := r.service.ELearningUser.RegisterElearningSendOTP(&param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "otp sent successfully", token)
}

func (r *Rest) RegisterElearningVerifyOTP(c *gin.Context) {
	sessionToken := c.GetHeader("X-Session-Token")
	if sessionToken == "" {
		response.Error(c, http.StatusUnauthorized, "session token is required", nil)
		return
	}

	var param model.VerifyOTPRequest
	err := c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	token, err := r.service.ELearningUser.RegisterElearningVerifyOTP(sessionToken, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "otp verified successfully", token)
}

func (r *Rest) RegisterElearningUserComplete(c *gin.Context) {
	sessionToken := c.GetHeader("X-Session-Token")
	if sessionToken == "" {
		response.Error(c, http.StatusUnauthorized, "session token is required", nil)
		return
	}

	var param model.ELearningCompleteRequest
	err := c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	token, err := r.service.ELearningUser.RegisterElearningUserComplete(sessionToken, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "user created successfully", token)
}

func (r *Rest) Login(c *gin.Context) {
	var param model.LoginRequest
	err := c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	param.IPAddress = c.ClientIP()
	param.UserAgent = c.GetHeader("User-Agent")

	token, err := r.service.ELearningUser.Login(&param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "login successfully", token)
}

func (r *Rest) Logout(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	token := strings.TrimPrefix(authHeader, "Bearer ")

	err := r.service.ELearningUser.Logout(token)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "logout successful", nil)
}

func (r *Rest) GetTeamDetails(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	result, err := r.service.ELearningUser.GetTeamDetails(userID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get team details", result)
}

func (r *Rest) GetElearningUserByName(c *gin.Context) {
	name := c.Query("name")
	result, err := r.service.ELearningUser.GetElearningUserByName(name)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get elearning user by name", result)
}

func (r *Rest) EnrollUserToCourse(c *gin.Context) {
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
		response.Error(c, http.StatusBadRequest, "failed to parse course id", err)
		return
	}

	var param model.EnrollUserToCourseParam
	err = c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	err = r.service.ELearningUser.EnrollUserToCourse(userID, courseID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to enroll user to course", nil)
}

func (r *Rest) UnenrollUserFromCourse(c *gin.Context) {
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
		response.Error(c, http.StatusBadRequest, "failed to parse course id", err)
		return
	}

	var param model.EnrollUserToCourseParam
	err = c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	err = r.service.ELearningUser.UnenrollUserFromCourse(userID, courseID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to unenroll user from course", nil)
}

func (r *Rest) AddParticipant(c *gin.Context) {
	var param model.AddParticipantRequest
	err := c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	result, err := r.service.ELearningUser.AddParticipant(&param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to add participant", result)
}

func (r *Rest) AddParticipantsBulk(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to get file", err)
		return
	}

	if !strings.HasSuffix(file.Filename, ".csv") {
		response.Error(c, http.StatusBadRequest, "file must be csv", nil)
		return
	}

	openFile, err := file.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to open file", err)
		return
	}
	defer openFile.Close()

	result, err := r.service.ELearningUser.AddParticipantsBulk(openFile)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	message := "participants processed successfully"
	if result.Summary.SkippedCount > 0 {
		message = fmt.Sprintf("processed %d participants, skipped %d duplicates",
			result.Summary.SuccessCount, result.Summary.SkippedCount)
	}

	response.Success(c, http.StatusOK, message, result)
}

func (r *Rest) GetMyProfile(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	result, err := r.service.ELearningUser.GetMyProfile(userID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get my profile", result)
}

func (r *Rest) UnenrollMe(c *gin.Context) {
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
		response.Error(c, http.StatusBadRequest, "failed to parse course id", err)
		return
	}

	err = r.service.ELearningUser.UnenrollMe(userID, courseID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to unenroll me", nil)
}

func (r *Rest) GetAllElearningUser(c *gin.Context) {
	result, err := r.service.ELearningUser.GetAllElearningUser()
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get all elearning user", result)
}

func (r *Rest) DeleteELearningUser(c *gin.Context) {
	userIDStr := c.Param("userID")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to parse user id", err)
		return
	}

	err = r.service.ELearningUser.DeleteELearningUser(userID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to delete elearning user", nil)
}

func (r *Rest) DownloadParticipantTemplate(c *gin.Context) {
	bom := "\xEF\xBB\xBF"
	csvContent := bom + `Asal Sekolah,Nama Tim,Nama Ketua,Nama Anggota 1,Nama Anggota 2
SMA Negeri 1 Jakarta,Team Alpha,John Doe,Jane Smith,Bob Johnson
SMA Negeri 2 Bandung,Team Beta,Alice Brown,Charlie Davis,Eve Wilson
`
	c.Header("Content-Disposition", "attachment; filename=template_participants.csv")
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.String(http.StatusOK, csvContent)
}
