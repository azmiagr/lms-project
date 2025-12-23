package rest

import (
	"net/http"
	"stuudi/model"
	"stuudi/pkg/response"

	"github.com/gin-gonic/gin"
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

	response.Success(c, http.StatusOK, "user created successfully", token)
}
