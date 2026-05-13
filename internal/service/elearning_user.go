package service

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/bcrypt"
	"github.com/azmiagr/lms-project/pkg/constant"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	apperrors "github.com/azmiagr/lms-project/pkg/errors"
	"github.com/azmiagr/lms-project/pkg/jwt"
	"github.com/azmiagr/lms-project/pkg/mail"
	"io"
	"log"
	"strings"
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
	GetElearningUserByName(name string) ([]*model.GetElearningUserByName, error)
	EnrollUserToCourse(teacherID, courseID uuid.UUID, param *model.EnrollUserToCourseParam) error
	UnenrollUserFromCourse(teacherID, courseID uuid.UUID, param *model.EnrollUserToCourseParam) error
	AddParticipant(param *model.AddParticipantRequest) (*model.AddParticipantResponse, error)
	AddParticipantsBulk(file io.Reader) (*model.BulkParticipantResponse, error)
	GetMyProfile(userID uuid.UUID) (*model.GetMyProfileResponse, error)
	UnenrollMe(userID uuid.UUID, courseID uuid.UUID) error
	GetAllElearningUser() ([]*model.GetAllElearningUserResponse, error)
	DeleteELearningUser(userID uuid.UUID) error
	Logout(token string) error
}

type ELearningUserService struct {
	db              *gorm.DB
	elearningRepo   repository.IELearningUserRepository
	otpRepo         repository.IOtpRepository
	bcrypt          bcrypt.Interface
	jwt             jwt.Interface
	schoolRepo      repository.ISchoolRepository
	teamRepo        repository.ITeamRepository
	expHistoryRepo  repository.IExpHistoryRepository
	courseRepo      repository.ICourseRepository
	teamMemberRepo  repository.ITeamMemberRepository
	userSessionRepo repository.IUserSessionRepository
}

func NewELearningUserService(elearningRepo repository.IELearningUserRepository, otpRepo repository.IOtpRepository, bcrypt bcrypt.Interface, jwt jwt.Interface, schoolRepo repository.ISchoolRepository, teamRepo repository.ITeamRepository, expHistoryRepo repository.IExpHistoryRepository, courseRepo repository.ICourseRepository, teamMemberRepo repository.ITeamMemberRepository, userSessionRepo repository.IUserSessionRepository) IELearningUserService {
	return &ELearningUserService{
		db:              mariadb.Connection,
		elearningRepo:   elearningRepo,
		otpRepo:         otpRepo,
		bcrypt:          bcrypt,
		jwt:             jwt,
		schoolRepo:      schoolRepo,
		teamRepo:        teamRepo,
		expHistoryRepo:  expHistoryRepo,
		courseRepo:      courseRepo,
		teamMemberRepo:  teamMemberRepo,
		userSessionRepo: userSessionRepo,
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
			Email:           &param.Email,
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

	user, err := s.elearningRepo.GetByUsernameOrEmail(tx, param.Identifier)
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

	err = s.userSessionRepo.DeleteUserSession(tx, user.ElearningUserID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to delete session")
	}

	tokenHash := repository.HashToken(token)
	expiresAt := time.Now().Add(6 * time.Hour)
	userSession := &entity.UserSession{
		SessionID:       uuid.New(),
		ElearningUserID: user.ElearningUserID,
		TokenHash:       tokenHash,
		DeviceInfo:      param.DeviceInfo,
		IpAddress:       param.IPAddress,
		UserAgent:       param.UserAgent,
		CreatedAt:       time.Now(),
		ExpiredAt:       expiresAt,
		LastActivity:    time.Now(),
	}

	err = s.userSessionRepo.CreateUserSession(tx, userSession)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create session")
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

func (s *ELearningUserService) Logout(token string) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	tokenHash := repository.HashToken(token)
	err := s.userSessionRepo.DeleteSessionByTokenHash(tx, tokenHash)
	if err != nil {
		return apperrors.InternalServer("failed to delete session")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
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

func (s *ELearningUserService) GetElearningUserByName(name string) ([]*model.GetElearningUserByName, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	users, err := s.elearningRepo.GetElearningUserByName(tx, name)
	if err != nil {
		return nil, apperrors.NotFound("user not found")
	}

	var result []*model.GetElearningUserByName
	for _, user := range users {
		result = append(result, &model.GetElearningUserByName{
			ElearningUserID: user.ElearningUserID,
			Name:            user.FirstName + " " + user.LastName,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return result, nil
}

func (s *ELearningUserService) EnrollUserToCourse(teacherID, courseID uuid.UUID, param *model.EnrollUserToCourseParam) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
		CourseID: courseID,
	})
	if err != nil {
		return apperrors.NotFound("course not found")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, courseID, teacherID)
	if err != nil {
		return apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return apperrors.BadRequest("you are not teaching this course")
	}

	user, err := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: param.ElearningUserID,
	})
	if err != nil {
		return apperrors.NotFound("user not found")
	}

	isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, courseID, param.ElearningUserID)
	if err != nil {
		return apperrors.InternalServer("failed to check if user is enrolled")
	}

	if isEnrolled {
		return apperrors.BadRequest("user is already enrolled")
	}

	err = s.elearningRepo.EnrollUserToCourse(tx, user.ElearningUserID, course.CourseID)
	if err != nil {
		return apperrors.InternalServer("failed to enroll user to course")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *ELearningUserService) UnenrollUserFromCourse(teacherID, courseID uuid.UUID, param *model.EnrollUserToCourseParam) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
		CourseID: courseID,
	})
	if err != nil {
		return apperrors.NotFound("course not found")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, courseID, teacherID)
	if err != nil {
		return apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return apperrors.BadRequest("you are not teaching this course")
	}

	user, err := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: param.ElearningUserID,
	})
	if err != nil {
		return apperrors.NotFound("user not found")
	}

	isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, courseID, param.ElearningUserID)
	if err != nil {
		return apperrors.InternalServer("failed to check if user is enrolled")
	}

	if !isEnrolled {
		return apperrors.BadRequest("user is not enrolled")
	}

	err = s.elearningRepo.UnenrollUserFromCourse(tx, user.ElearningUserID, course.CourseID)
	if err != nil {
		return apperrors.InternalServer("failed to unenroll user from course")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *ELearningUserService) AddParticipant(param *model.AddParticipantRequest) (*model.AddParticipantResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	var schoolID uuid.UUID
	existingSchool, err := s.schoolRepo.GetSchoolByName(tx, param.School)
	if err == nil {
		schoolID = existingSchool.SchoolID
	} else {
		newSchool := &entity.School{
			SchoolID: uuid.New(),
			Name:     param.School,
		}
		err = s.schoolRepo.CreateSchool(tx, newSchool)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create school")
		}
		schoolID = newSchool.SchoolID
	}

	password := generatePassword(param.LeaderName, param.TeamName)
	password = strings.ToLower(password)

	hashedPassword, err := s.bcrypt.GenerateFromPassword(password)
	if err != nil {
		return nil, apperrors.InternalServer("failed to generate password")
	}

	nameParts := strings.Fields(param.LeaderName)
	firstName := ""
	lastName := ""
	if len(nameParts) > 0 {
		firstName = nameParts[0]
	}
	if len(nameParts) > 1 {
		lastName = strings.Join(nameParts[1:], " ")
	}

	sequence, err := s.elearningRepo.GetNextUserSequence(tx)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get next user sequence")
	}

	username := fmt.Sprintf("STU%04d", sequence)

	user := &entity.ELearningUser{
		ElearningUserID: uuid.New(),
		RoleID:          constant.RoleStudent,
		Email:           nil,
		SchoolID:        &schoolID,
		CityID:          nil,
		Username:        username,
		FirstName:       firstName,
		LastName:        lastName,
		Password:        hashedPassword,
		Status:          "active",
	}

	err = s.elearningRepo.CreateELearningUser(tx, user)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create user")
	}

	team := &entity.Team{
		TeamID:          uuid.New(),
		ElearningUserID: user.ElearningUserID,
		Name:            param.TeamName,
	}

	err = s.teamRepo.CreateTeam(tx, team)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create team")
	}

	for _, teamMember := range param.Members {
		member := &entity.TeamMember{
			TeamMemberID: uuid.New(),
			TeamID:       team.TeamID,
			Name:         teamMember.Name,
		}

		err = s.teamMemberRepo.CreateTeamMember(tx, member)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create team member")
		}

	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}
	return &model.AddParticipantResponse{
		ElearningUserID: user.ElearningUserID,
		Username:        username,
		Password:        password,
		TeamName:        team.Name,
		School:          param.School,
	}, nil
}

func (s *ELearningUserService) addSingleParticipantInTx(tx *gorm.DB, param *model.AddParticipantRequest) (*model.AddParticipantResponse, error) {
	var schoolID uuid.UUID
	existingSchool, err := s.schoolRepo.GetSchoolByName(tx, param.School)
	if err == nil {
		schoolID = existingSchool.SchoolID
	} else {
		newSchool := &entity.School{
			SchoolID: uuid.New(),
			Name:     param.School,
		}
		err = s.schoolRepo.CreateSchool(tx, newSchool)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create school")
		}
		schoolID = newSchool.SchoolID
	}

	password := generatePassword(param.LeaderName, param.TeamName)
	password = strings.ToLower(password)

	hashedPassword, err := s.bcrypt.GenerateFromPassword(password)
	if err != nil {
		return nil, apperrors.InternalServer("failed to generate password")
	}

	nameParts := strings.Fields(param.LeaderName)
	firstName := ""
	lastName := ""
	if len(nameParts) > 0 {
		firstName = nameParts[0]
	}
	if len(nameParts) > 1 {
		lastName = strings.Join(nameParts[1:], " ")
	}

	sequence, err := s.elearningRepo.GetNextUserSequence(tx)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get next user sequence")
	}

	username := fmt.Sprintf("STU%04d", sequence)

	user := &entity.ELearningUser{
		ElearningUserID: uuid.New(),
		RoleID:          constant.RoleStudent,
		Email:           nil,
		SchoolID:        &schoolID,
		CityID:          nil,
		Username:        username,
		FirstName:       firstName,
		LastName:        lastName,
		Password:        hashedPassword,
		Status:          "active",
	}

	err = s.elearningRepo.CreateELearningUser(tx, user)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create user")
	}

	team := &entity.Team{
		TeamID:          uuid.New(),
		ElearningUserID: user.ElearningUserID,
		Name:            param.TeamName,
	}

	err = s.teamRepo.CreateTeam(tx, team)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create team")
	}

	for _, teamMember := range param.Members {
		member := &entity.TeamMember{
			TeamMemberID: uuid.New(),
			TeamID:       team.TeamID,
			Name:         teamMember.Name,
		}

		err = s.teamMemberRepo.CreateTeamMember(tx, member)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create team member")
		}
	}

	return &model.AddParticipantResponse{
		ElearningUserID: user.ElearningUserID,
		Username:        username,
		Password:        password,
		TeamName:        team.Name,
		School:          param.School,
	}, nil
}

func (s *ELearningUserService) AddParticipantsBulk(file io.Reader) (*model.BulkParticipantResponse, error) {
	participants, err := s.parseCSV(file)
	if err != nil {
		return nil, apperrors.BadRequest("failed to parse CSV: " + err.Error())
	}

	if len(participants) == 0 {
		return nil, apperrors.BadRequest("no participants found in CSV")
	}

	tx := s.db.Begin()
	defer tx.Rollback()

	var success []*model.AddParticipantResponse
	var skipped []model.SkippedParticipant

	seenTeams := make(map[string]bool)

	for i, param := range participants {
		rowNum := i + 2
		if seenTeams[param.TeamName] {
			skipped = append(skipped, model.SkippedParticipant{
				RowNumber:  rowNum,
				TeamName:   param.TeamName,
				LeaderName: param.LeaderName,
				School:     param.School,
				Reason:     "duplicate team name in CSV",
			})
			continue
		}

		existingTeam, err := s.teamRepo.GetTeamByName(tx, param.TeamName)
		if err == nil && existingTeam != nil {
			skipped = append(skipped, model.SkippedParticipant{
				RowNumber:  rowNum,
				TeamName:   param.TeamName,
				LeaderName: param.LeaderName,
				School:     param.School,
				Reason:     "team name already exists",
			})
			continue
		}

		existingUser, err := s.elearningRepo.GetUserByNameAndSchool(tx, param.LeaderName, param.School)
		if err == nil && existingUser != nil {
			skipped = append(skipped, model.SkippedParticipant{
				RowNumber:  rowNum,
				TeamName:   param.TeamName,
				LeaderName: param.LeaderName,
				School:     param.School,
				Reason:     "leader already exists in this school",
			})
			continue
		}

		result, err := s.addSingleParticipantInTx(tx, param)
		if err != nil {
			skipped = append(skipped, model.SkippedParticipant{
				RowNumber:  rowNum,
				TeamName:   param.TeamName,
				LeaderName: param.LeaderName,
				School:     param.School,
				Reason:     err.Error(),
			})
			continue
		}

		seenTeams[param.TeamName] = true
		success = append(success, result)
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.BulkParticipantResponse{
		Success: success,
		Skipped: skipped,
		Summary: model.BulkSummary{
			TotalRows:    len(participants),
			SuccessCount: len(success),
			SkippedCount: len(skipped),
		},
	}, nil
}

func (s *ELearningUserService) GetMyProfile(userID uuid.UUID) (*model.GetMyProfileResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	user, err := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: userID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get user")
	}

	var email *string
	if user.Email != nil {
		email = user.Email
	}

	return &model.GetMyProfileResponse{
		Username: user.Username,
		Email:    *email,
		TotalExp: user.TotalExp,
	}, nil
}

func (s *ELearningUserService) UnenrollMe(userID uuid.UUID, courseID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
		CourseID: courseID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("course not found")
		}
		return apperrors.InternalServer("failed to get course")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, course.CourseID, userID)
	if err != nil {
		return apperrors.InternalServer("failed to check if user is teaching course")
	}

	if isTeaching {
		err = s.elearningRepo.RemoveTeacher(tx, course.CourseID, userID)
		if err != nil {
			return apperrors.InternalServer("failed to remove from teaching")
		}
	} else {
		isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, course.CourseID, userID)
		if err != nil {
			return apperrors.InternalServer("failed to check if user is enrolled in course")
		}

		if !isEnrolled {
			return apperrors.BadRequest("user is not enrolled or teaching this course")
		}

		err = s.elearningRepo.UnenrollUserFromCourse(tx, userID, course.CourseID)
		if err != nil {
			return apperrors.InternalServer("failed to unenroll user from course")
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *ELearningUserService) GetAllElearningUser() ([]*model.GetAllElearningUserResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	users, err := s.elearningRepo.GetAllElearningUser(tx)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get all elearning users")
	}

	var response []*model.GetAllElearningUserResponse
	for _, user := range users {

		var teamMembers []model.MembersResponse
		var teamName string

		if user.Team != nil {
			teamName = user.Team.Name

			for _, member := range user.Team.TeamMembers {
				teamMembers = append(teamMembers, model.MembersResponse{
					TeamMemberID: member.TeamMemberID,
					Name:         member.Name,
				})
			}
		}

		var schoolID uuid.UUID
		if user.SchoolID != nil {
			schoolID = *user.SchoolID
		}

		school, err := s.schoolRepo.GetSchool(tx, model.SchoolParam{
			SchoolID: schoolID,
		})
		if err != nil {
			return nil, apperrors.InternalServer("failed to get school")
		}

		password := generatePassword(user.FirstName+" "+user.LastName, teamName)

		response = append(response, &model.GetAllElearningUserResponse{
			ElearningUserID: user.ElearningUserID,
			Username:        user.Username,
			TeamName:        teamName,
			LeaderName:      user.FirstName + " " + user.LastName,
			School:          school.Name,
			TeamMembers:     teamMembers,
			Password:        strings.ToLower(password),
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return response, nil
}

func (s *ELearningUserService) DeleteELearningUser(userID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	user, err := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: userID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("user not found")
		}
		return apperrors.InternalServer("failed to get user")
	}

	if user.RoleID != constant.RoleStudent {
		return apperrors.BadRequest("only student accounts can be deleted")
	}

	err = s.elearningRepo.DeleteELearningUser(tx, userID)
	if err != nil {
		if err == gorm.ErrInvalidData {
			return apperrors.BadRequest("cannot delete user with active quiz or exam attempts")
		}
		return apperrors.InternalServer("failed to delete elearning user")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *ELearningUserService) parseCSV(file io.Reader) ([]*model.AddParticipantRequest, error) {
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	content = bytes.TrimPrefix(content, []byte("\xEF\xBB\xBF"))
	content = bytes.ReplaceAll(content, []byte("\""), []byte(""))

	reader := csv.NewReader(bytes.NewReader(content))
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if err != nil {
		return nil, err
	}

	if len(header) != 5 {
		reader = csv.NewReader(bytes.NewReader(content))
		reader.LazyQuotes = true
		reader.FieldsPerRecord = -1
		reader.Comma = ';'
		header, _ = reader.Read()
	}

	expectedHeader := []string{"Asal Sekolah", "Nama Tim", "Nama Ketua", "Nama Anggota 1", "Nama Anggota 2"}
	if len(header) != 5 {
		return nil, fmt.Errorf("invalid CSV format: expected 5 columns, got %d", len(header))
	}

	for i, col := range expectedHeader {
		if strings.TrimSpace(header[i]) != col {
			return nil, fmt.Errorf("invalid header at column %d: expected '%s', got '%s'", i+1, col, header[i])
		}
	}

	var participants []*model.AddParticipantRequest
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, err
		}

		if len(record) < 5 {
			continue
		}

		participant := &model.AddParticipantRequest{
			School:     strings.TrimSpace(record[0]),
			TeamName:   strings.TrimSpace(record[1]),
			LeaderName: strings.TrimSpace(record[2]),
			Members: []model.AddTeamMemberRequest{
				{Name: strings.TrimSpace(record[3])},
				{Name: strings.TrimSpace(record[4])},
			},
		}
		participants = append(participants, participant)
	}

	return participants, nil
}

func generatePassword(leaderName, teamName string) string {
	getFirstTwo := func(s string) string {
		if len(s) >= 2 {
			return s[:2]
		}
		return s
	}
	getLastTwo := func(s string) string {
		if len(s) >= 2 {
			return s[len(s)-2:]
		}
		return s
	}

	leaderName = strings.TrimSpace(leaderName)
	teamName = strings.TrimSpace(teamName)

	p1 := getFirstTwo(leaderName)
	p2 := getFirstTwo(teamName)
	p3 := getLastTwo(leaderName)
	p4 := getLastTwo(teamName)

	return fmt.Sprintf("%s%s%s%s", p1, p2, p3, p4)
}
