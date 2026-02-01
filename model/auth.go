package model

import "github.com/google/uuid"

type UserRegisterRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=8"`
}

type ELearningRegisterRequest struct {
	FirstName string    `json:"first_name" binding:"required"`
	LastName  string    `json:"last_name" binding:"required"`
	Email     string    `json:"email" binding:"required,email"`
	Password  string    `json:"password" binding:"required,min=8"`
	SchoolID  uuid.UUID `json:"school_id" binding:"required"`
	CityID    uuid.UUID `json:"city_id" binding:"required"`
}

type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"`
	Password   string `json:"password" binding:"required"`
	DeviceInfo string `json:"device_info,omitempty"`
	IPAddress  string `json:"-"`
	UserAgent  string `json:"-"`
}

type AuthResponse struct {
	Token    string `json:"token"`
	UserType string `json:"user_type"`
}

type SendOTPRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type SendOTPResponse struct {
	SessionToken string `json:"session_token"`
}

type VerifyOTPRequest struct {
	OTP string `json:"otp" binding:"required"`
}

type VerifyOTPResponse struct {
	SessionToken string `json:"session_token"`
}

type ELearningCompleteRequest struct {
	FirstName       string    `json:"first_name" binding:"required"`
	LastName        string    `json:"last_name" binding:"required"`
	Password        string    `json:"password" binding:"required,min=8"`
	ConfirmPassword string    `json:"confirm_password" binding:"required"`
	SchoolName      string    `json:"school_name" binding:"required"`
	CityID          uuid.UUID `json:"city_id" binding:"required"`
	Year            int       `json:"year" binding:"required"`
}

type UserCompleteRequest struct {
	FirstName       string `json:"first_name" binding:"required"`
	LastName        string `json:"last_name" binding:"required"`
	Password        string `json:"password" binding:"required"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}
