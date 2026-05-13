package rest

import (
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (r *Rest) RegisterSendOTP(c *gin.Context) {
	var param model.SendOTPRequest
	err := c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	token, err := r.service.User.RegisterSendOTP(&param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to send otp", token)
}

func (r *Rest) RegisterVerifyOTP(c *gin.Context) {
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

	token, err := r.service.User.RegisterVerifyOTP(sessionToken, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to verify otp", token)
}

func (r *Rest) RegisterComplete(c *gin.Context) {
	sessionToken := c.GetHeader("X-Session-Token")
	if sessionToken == "" {
		response.Error(c, http.StatusUnauthorized, "session token is required", nil)
		return
	}

	var param model.UserCompleteRequest
	err := c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	token, err := r.service.User.RegisterComplete(sessionToken, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "sucess to create user", token)
}
