package service

import (
	"errors"
	"stuudi/entity"
	"stuudi/internal/repository"
	"stuudi/model"
	"stuudi/pkg/bcrypt"
	"stuudi/pkg/database/mariadb"
	"stuudi/pkg/jwt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IELearningUserService interface {
	Register(req model.ELearningRegisterRequest) (*model.AuthResponse, error)
	Login(req model.LoginRequest) (*model.AuthResponse, error)
}

type ELearningUserService struct {
	db            *gorm.DB
	elearningRepo repository.IELearningUserRepository
	bcrypt        bcrypt.Interface
	jwt           jwt.Interface
}

func NewELearningUserService(elearningRepo repository.IELearningUserRepository, bcrypt bcrypt.Interface, jwt jwt.Interface) IELearningUserService {
	return &ELearningUserService{
		db:            mariadb.Connection,
		elearningRepo: elearningRepo,
		bcrypt:        bcrypt,
		jwt:           jwt,
	}
}

func (s *ELearningUserService) Register(req model.ELearningRegisterRequest) (*model.AuthResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	existingUser, _ := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		Email: req.Email,
	})

	if existingUser != nil {
		return nil, errors.New("email already registered")
	}

	role, err := s.elearningRepo.GetELearningRoleByName(tx, "student")
	if err != nil {
		return nil, errors.New("role not found, please seed the database first")
	}

	hashedPassword, err := s.bcrypt.GenerateFromPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &entity.ELearningUser{
		ElearningUserID: uuid.New(),
		RoleID:          role.RoleID,
		SchoolID:        req.SchoolID,
		CityID:          req.CityID,
		FirstName:       req.FirstName,
		LastName:        req.LastName,
		Email:           req.Email,
		Password:        hashedPassword,
	}

	err = s.elearningRepo.CreateELearningUser(nil, user)
	if err != nil {
		return nil, err
	}

	token, err := s.jwt.CreateJWTToken(user.ElearningUserID, role.RoleName, "elearning")
	if err != nil {
		return nil, err
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		Token:    token,
		UserType: "elearning",
	}, nil
}

func (s *ELearningUserService) Login(req model.LoginRequest) (*model.AuthResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	user, err := s.elearningRepo.GetELearningUser(tx, model.UserParam{
		Email: req.Email,
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, err
	}

	err = s.bcrypt.CompareAndHashPassword(user.Password, req.Password)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}
	role, err := s.elearningRepo.GetELearningRoleByName(tx, "student")
	if err != nil {
		return nil, err
	}

	token, err := s.jwt.CreateJWTToken(user.ElearningUserID, role.RoleName, "elearning")
	if err != nil {
		return nil, err
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{
		Token:    token,
		UserType: "elearning",
	}, nil
}
