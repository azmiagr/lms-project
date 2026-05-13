package service

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/bcrypt"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	"github.com/azmiagr/lms-project/pkg/jwt"
	"github.com/azmiagr/lms-project/pkg/mail"
	"time"

	apperrors "github.com/azmiagr/lms-project/pkg/errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IUserService interface {
	RegisterSendOTP(param *model.SendOTPRequest) (*model.SendOTPResponse, error)
	RegisterVerifyOTP(sessionToken string, param *model.VerifyOTPRequest) (*model.VerifyOTPResponse, error)
	RegisterComplete(sessionToken string, param *model.UserCompleteRequest) (*model.AuthResponse, error)
	GetUser(param model.UserParam) (*entity.User, error)
}

type UserService struct {
	db       *gorm.DB
	userRepo repository.IUserRepository
	otpRepo  repository.IOtpRepository
	bcrypt   bcrypt.Interface
	jwt      jwt.Interface
}

func NewUserService(userRepo repository.IUserRepository, otpRepo repository.IOtpRepository, bcrypt bcrypt.Interface, jwt jwt.Interface) IUserService {
	return &UserService{
		db:       mariadb.Connection,
		userRepo: userRepo,
		otpRepo:  otpRepo,
		bcrypt:   bcrypt,
		jwt:      jwt,
	}
}

func (s *UserService) RegisterSendOTP(param *model.SendOTPRequest) (*model.SendOTPResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	existingUser, err := s.userRepo.GetUser(tx, model.UserParam{
		Email: param.Email,
	})
	if err == nil && existingUser.Status == "active" {
		return nil, apperrors.Conflict("user already exists")
	}

	var userID uuid.UUID
	if err == nil && existingUser.Status == "inactive" {
		userID = existingUser.UserID
		_ = s.otpRepo.DeleteOtpByUserID(tx, userID)
	} else {
		role, err := s.userRepo.GetOrganizerRoleByName(tx, "organizer")
		if err != nil {
			return nil, apperrors.InternalServer("role not found")
		}
		newUser := &entity.User{
			UserID:    uuid.New(),
			RoleID:    role.RoleID,
			Email:     param.Email,
			Password:  "",
			FirstName: "",
			LastName:  "",
			Status:    "inactive",
		}

		err = s.userRepo.CreateUser(tx, newUser)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create user")
		}
		userID = newUser.UserID
	}

	code := mail.GenerateCode()
	otp := &entity.OtpCode{
		OtpID:  uuid.New(),
		UserID: &userID,
		Code:   code,
	}

	err = s.otpRepo.CreateOtp(tx, otp)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create otp")
	}

	err = mail.SendEmail(param.Email, "Your OTP Code: ", code)
	if err != nil {
		return nil, apperrors.InternalServer("failed to send email")
	}

	sessionToken, err := s.jwt.CreateRegistrationSessionToken(param.Email, false)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create session token")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.SendOTPResponse{
		SessionToken: sessionToken,
	}, nil
}

func (s *UserService) RegisterVerifyOTP(sessionToken string, param *model.VerifyOTPRequest) (*model.VerifyOTPResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	claims, err := s.jwt.ValidateRegistrationSessionToken(sessionToken)
	if err != nil {
		return nil, apperrors.Unauthorized("invalid session token")
	}

	user, err := s.userRepo.GetUser(tx, model.UserParam{
		Email: claims.Email,
	})
	if err != nil {
		return nil, apperrors.Unauthorized("user not found")
	}

	otp, err := s.otpRepo.GetOtp(tx, model.GetOtp{
		UserID: user.UserID,
	})
	if err != nil {
		return nil, apperrors.Unauthorized("otp not found")
	}

	if otp.Code != param.OTP {
		return nil, apperrors.Unauthorized("invalid otp")
	}

	if time.Since(otp.CreatedAt) > 15*time.Minute {
		return nil, apperrors.Unauthorized("otp expired")
	}

	newToken, err := s.jwt.CreateRegistrationSessionToken(claims.Email, true)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create session token")
	}

	err = s.otpRepo.DeleteOtp(tx, otp)
	if err != nil {
		return nil, apperrors.InternalServer("failed to delete otp")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.VerifyOTPResponse{
		SessionToken: newToken,
	}, nil
}

func (s *UserService) RegisterComplete(sessionToken string, param *model.UserCompleteRequest) (*model.AuthResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	claims, err := s.jwt.ValidateRegistrationSessionToken(sessionToken)
	if err != nil {
		return nil, apperrors.Unauthorized("invalid session")
	}

	if !claims.Verified {
		return nil, apperrors.Unauthorized("email not verified")
	}

	user, err := s.userRepo.GetUser(tx, model.UserParam{
		Email: claims.Email,
	})
	if err != nil {
		return nil, apperrors.NotFound("user not found")
	}

	if param.Password != param.ConfirmPassword {
		return nil, apperrors.Unauthorized("password mismatch")
	}

	hashedPassword, err := s.bcrypt.GenerateFromPassword(param.Password)
	if err != nil {
		return nil, apperrors.InternalServer("failed to hash password")
	}

	user.FirstName = param.FirstName
	user.LastName = param.LastName
	user.Password = hashedPassword
	user.Status = "active"

	err = s.userRepo.UpdateUser(tx, user)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update user")
	}

	_ = s.otpRepo.DeleteOtpByUserID(tx, user.UserID)

	role, err := s.userRepo.GetOrganizerRoleByName(tx, "organizer")
	if err != nil {
		return nil, apperrors.InternalServer("failed to get role")
	}

	token, err := s.jwt.CreateJWTToken(user.UserID, role.RoleName, "organizer")
	if err != nil {
		return nil, apperrors.InternalServer("failed to create token")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to create token")
	}

	return &model.AuthResponse{
		Token:    token,
		UserType: "user",
	}, nil

}

func (u *UserService) GetUser(param model.UserParam) (*entity.User, error) {
	return u.userRepo.GetUser(u.db, param)
}
