package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"

	"gorm.io/gorm"
)

type IUserRepository interface {
	CreateUser(tx *gorm.DB, user *entity.User) error
	GetUser(tx *gorm.DB, param model.UserParam) (*entity.User, error)
	GetOrganizerRoleByName(tx *gorm.DB, roleName string) (*entity.OrganizerRole, error)
	UpdateUser(tx *gorm.DB, user *entity.User) error
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) IUserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) CreateUser(tx *gorm.DB, user *entity.User) error {
	err := tx.Create(user).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *UserRepository) GetUser(tx *gorm.DB, param model.UserParam) (*entity.User, error) {
	var user entity.User
	err := tx.Where(&param).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetOrganizerRoleByName(tx *gorm.DB, roleName string) (*entity.OrganizerRole, error) {
	var role entity.OrganizerRole
	err := tx.Where("role_name = ?", roleName).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *UserRepository) UpdateUser(tx *gorm.DB, user *entity.User) error {
	err := tx.Save(&user).Error
	if err != nil {
		return err
	}
	return nil
}
