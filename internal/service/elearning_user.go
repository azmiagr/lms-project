package service

import (
	"stuudi/entity"
	"stuudi/internal/repository"
	"stuudi/model"
	"stuudi/pkg/bcrypt"
	"stuudi/pkg/database/mariadb"
	apperrors "stuudi/pkg/errors"
	"stuudi/pkg/jwt"
	"stuudi/pkg/mail"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IELearningUserService interface {
	RegisterElearningSendOTP(param *model.SendOTPRequest) (*model.SendOTPResponse, error)
	RegisterElearningVerifyOTP(sessionToken string, param *model.VerifyOTPRequest) (*model.VerifyOTPResponse, error)
	RegisterElearningUserComplete(sessionToken string, param *model.ELearningCompleteRequest) (*model.AuthResponse, error)
}

type ELearningUserService struct {
	db            *gorm.DB
	elearningRepo repository.IELearningUserRepository
	otpRepo       repository.IOtpRepository
	bcrypt        bcrypt.Interface
	jwt           jwt.Interface
	schoolRepo    repository.ISchoolRepository
}

func NewELearningUserService(elearningRepo repository.IELearningUserRepository, otpRepo repository.IOtpRepository, bcrypt bcrypt.Interface, jwt jwt.Interface, schoolRepo repository.ISchoolRepository) IELearningUserService {
	return &ELearningUserService{
		db:            mariadb.Connection,
		elearningRepo: elearningRepo,
		otpRepo:       otpRepo,
		bcrypt:        bcrypt,
		jwt:           jwt,
		schoolRepo:    schoolRepo,
	}
}

func (s *ELearningUserService) RegisterElearningSendOTP(param *model.SendOTPRequest) (*model.SendOTPResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	existingUser, err := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		Email: param.Email,
	})
	if err == nil && existingUser.Status == "active" {
		return nil, apperrors.Conflict("user already exists")
	}

	var userID uuid.UUID
	if err == nil && existingUser.Status == "inactive" {
		userID = existingUser.ElearningUserID
		_ = s.otpRepo.DeleteOtpByELearningUserID(tx, userID)
	} else {
		role, err := s.elearningRepo.GetELearningRoleByName(tx, "student")
		if err != nil {
			return nil, apperrors.InternalServer("failed to get role")
		}
		newElearningUser := &entity.ELearningUser{
			ElearningUserID: uuid.New(),
			RoleID:          role.RoleID,
			Email:           param.Email,
			SchoolID:        uuid.Nil,
			CityID:          uuid.Nil,
			Password:        "",
			FirstName:       "",
			LastName:        "",
			Status:          "inactive",
		}

		err = s.elearningRepo.CreateELearningUser(tx, newElearningUser)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create user")
		}
		userID = newElearningUser.ElearningUserID
	}

	code := mail.GenerateCode()
	otp := &entity.OtpCode{
		OtpID:           uuid.New(),
		ElearningUserID: &userID,
		Code:            code,
	}

	err = s.otpRepo.CreateOtp(tx, otp)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create otp")
	}

	// Temporarily disabled for testing
	// err = mail.SendEmail(param.Email, "Your OTP Code: ", code)
	// if err != nil {
	// 	return nil, apperrors.InternalServer("failed to send email")
	// }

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

func (s *ELearningUserService) RegisterElearningVerifyOTP(sessionToken string, param *model.VerifyOTPRequest) (*model.VerifyOTPResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	claims, err := s.jwt.ValidateRegistrationSessionToken(sessionToken)
	if err != nil {
		return nil, apperrors.Unauthorized("invalid session token")
	}

	user, err := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		Email: claims.Email,
	})
	if err != nil {
		return nil, apperrors.Unauthorized("user not found")
	}

	otp, err := s.otpRepo.GetOtp(tx, model.GetOtp{
		ElearningUserID: user.ElearningUserID,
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

func (s *ELearningUserService) RegisterElearningUserComplete(sessionToken string, param *model.ELearningCompleteRequest) (*model.AuthResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	claims, err := s.jwt.ValidateRegistrationSessionToken(sessionToken)
	if err != nil {
		return nil, apperrors.Unauthorized("invalid session token")
	}

	if !claims.Verified {
		return nil, apperrors.Unauthorized("user not verified")
	}

	elearningUser, err := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		Email: claims.Email,
	})
	if err != nil {
		return nil, apperrors.Unauthorized("user not found")
	}

	if param.Password != param.ConfirmPassword {
		return nil, apperrors.Unauthorized("password mismatch")
	}

	hashedPassword, err := s.bcrypt.GenerateFromPassword(param.Password)
	if err != nil {
		return nil, apperrors.InternalServer("failed to hash password")
	}

	var schoolID uuid.UUID
	existingSchool, err := s.schoolRepo.GetSchoolByName(tx, param.SchoolName)
	if err == nil {
		schoolID = existingSchool.SchoolID
	} else {
		newSchool := &entity.School{
			SchoolID: uuid.New(),
			Name:     param.SchoolName,
		}
		err = s.schoolRepo.CreateSchool(tx, newSchool)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create school")
		}
		schoolID = newSchool.SchoolID
	}

	elearningUser.FirstName = param.FirstName
	elearningUser.LastName = param.LastName
	elearningUser.Password = hashedPassword
	elearningUser.SchoolID = schoolID
	elearningUser.CityID = param.CityID
	elearningUser.Status = "active"

	err = s.elearningRepo.UpdateELearningUser(tx, elearningUser)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update user")
	}

	_ = s.otpRepo.DeleteOtpByELearningUserID(tx, elearningUser.ElearningUserID)

	role, err := s.elearningRepo.GetELearningRoleByName(tx, "student")
	if err != nil {
		return nil, apperrors.InternalServer("failed to get role")
	}

	token, err := s.jwt.CreateJWTToken(elearningUser.ElearningUserID, role.RoleName, "elearning")
	if err != nil {
		return nil, apperrors.InternalServer("failed to create token")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.AuthResponse{
		Token:    token,
		UserType: "elearning",
	}, nil
}
