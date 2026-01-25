package service

import (
	"log"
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
	GetELearningUser(param model.UserParam) (*entity.ELearningUser, error)
	Login(param *model.LoginRequest) (*model.AuthResponse, error)
	GetTeamDetails(userID uuid.UUID) (*model.GetTeamDetails, error)
	AwardExp(tx *gorm.DB, userID uuid.UUID, contentID uuid.UUID, exp int, reason string) (bool, error)
}

type ELearningUserService struct {
	db             *gorm.DB
	elearningRepo  repository.IELearningUserRepository
	otpRepo        repository.IOtpRepository
	bcrypt         bcrypt.Interface
	jwt            jwt.Interface
	schoolRepo     repository.ISchoolRepository
	teamRepo       repository.ITeamRepository
	expHistoryRepo repository.IExpHistoryRepository
}

func NewELearningUserService(elearningRepo repository.IELearningUserRepository, otpRepo repository.IOtpRepository, bcrypt bcrypt.Interface, jwt jwt.Interface, schoolRepo repository.ISchoolRepository, teamRepo repository.ITeamRepository, expHistoryRepo repository.IExpHistoryRepository) IELearningUserService {
	return &ELearningUserService{
		db:             mariadb.Connection,
		elearningRepo:  elearningRepo,
		otpRepo:        otpRepo,
		bcrypt:         bcrypt,
		jwt:            jwt,
		schoolRepo:     schoolRepo,
		teamRepo:       teamRepo,
		expHistoryRepo: expHistoryRepo,
	}
}

func (s *ELearningUserService) GetELearningUser(param model.UserParam) (*entity.ELearningUser, error) {
	return s.elearningRepo.GetELearningUser(s.db, param)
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
			SchoolID:        nil,
			CityID:          nil,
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

	// Temporarily disabled for testing - SMTP timeout issue
	// err = mail.SendEmail(param.Email, "Your OTP Code: ", code)
	// if err != nil {
	// 	return nil, apperrors.InternalServer("failed to send email")
	// }
	log.Printf("OTP Code for %s: %s", param.Email, code)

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
	elearningUser.SchoolID = &schoolID
	elearningUser.CityID = &param.CityID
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

	team := &entity.Team{
		TeamID:          uuid.New(),
		Name:            "",
		ElearningUserID: elearningUser.ElearningUserID,
	}

	err = s.teamRepo.CreateTeam(tx, team)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create team")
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

func (s *ELearningUserService) Login(param *model.LoginRequest) (*model.AuthResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	user, err := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		Email: param.Email,
	})
	if err != nil {
		return nil, apperrors.Unauthorized("user not found")
	}

	err = s.bcrypt.CompareAndHashPassword(user.Password, param.Password)
	if err != nil {
		return nil, apperrors.Unauthorized("invalid password")
	}

	role, err := s.elearningRepo.GetELearningRole(tx, model.UserParam{
		RoleID: user.RoleID,
	})
	if err != nil {
		return nil, apperrors.Unauthorized("role not found")
	}

	token, err := s.jwt.CreateJWTToken(user.ElearningUserID, role.RoleName, "elearning")
	if err != nil {
		return nil, apperrors.InternalServer("failed to create token")
	}

	return &model.AuthResponse{
		Token:    token,
		UserType: "elearning",
	}, nil
}

func (s *ELearningUserService) GetTeamDetails(userID uuid.UUID) (*model.GetTeamDetails, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	user, err := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: userID,
	})
	if err != nil {
		return nil, apperrors.Unauthorized("user not found")
	}

	if user.SchoolID == nil {
		return nil, apperrors.Unauthorized("user not found")
	}

	school, err := s.schoolRepo.GetSchool(tx, model.SchoolParam{
		SchoolID: *user.SchoolID,
	})
	if err != nil {
		return nil, apperrors.Unauthorized("user not found")
	}

	var teamMembers []model.MembersResponse
	for _, member := range user.Team.TeamMembers {
		teamMembers = append(teamMembers, model.MembersResponse{
			TeamMemberID: member.TeamMemberID,
			Name:         member.Name,
			NIS:          member.NIS,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	teamDetails := &model.GetTeamDetails{
		TeamID:     user.Team.TeamID,
		TeamName:   user.Team.Name,
		School:     school.Name,
		NIS:        user.NIS,
		TeamLeader: user.FirstName + " " + user.LastName,
		TeamMember: teamMembers,
	}

	return teamDetails, nil
}

func (s *ELearningUserService) AwardExp(tx *gorm.DB, userID uuid.UUID, contentID uuid.UUID, exp int, reason string) (bool, error) {
	existingHistory, err := s.expHistoryRepo.GetByContentAndUser(tx, contentID, userID, reason)
	if err == nil && existingHistory != nil {
		return false, nil
	}

	user, err := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: userID,
	})
	if err != nil {
		return false, apperrors.Unauthorized("user not found")
	}

	user.TotalExp += exp
	err = s.elearningRepo.UpdateELearningUser(tx, user)
	if err != nil {
		return false, apperrors.InternalServer("failed to update user")
	}

	history := &entity.ExpHistory{
		ExpHistoryID:    uuid.New(),
		ElearningUserID: userID,
		ContentID:       &contentID,
		ExpEarned:       exp,
		Reason:          reason,
	}

	err = s.expHistoryRepo.CreateExpHistory(tx, history)
	if err != nil {
		return false, apperrors.InternalServer("failed to create exp history")
	}

	return true, nil
}
