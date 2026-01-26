package repository

import (
	"stuudi/entity"
	"stuudi/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IELearningUserRepository interface {
	CreateELearningUser(tx *gorm.DB, user *entity.ELearningUser) error
	GetELearningUser(tx *gorm.DB, param model.UserParam) (*entity.ELearningUser, error)
	GetELearningRoleByName(tx *gorm.DB, roleName string) (*entity.ELearningRole, error)
	UpdateELearningUser(tx *gorm.DB, user *entity.ELearningUser) error
	GetELearningRole(tx *gorm.DB, param model.UserParam) (*entity.ELearningRole, error)
	GetUsersByIDs(tx *gorm.DB, userIDs []uuid.UUID) ([]*entity.ELearningUser, error)
}

type ELearningUserRepository struct {
	db *gorm.DB
}

func NewELearningUserRepository(db *gorm.DB) IELearningUserRepository {
	return &ELearningUserRepository{
		db: db,
	}
}

func (r *ELearningUserRepository) CreateELearningUser(tx *gorm.DB, user *entity.ELearningUser) error {
	err := tx.Create(user).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ELearningUserRepository) GetELearningUser(tx *gorm.DB, param model.UserParam) (*entity.ELearningUser, error) {
	var user entity.ELearningUser
	err := tx.Preload("Team.TeamMembers").Where(&param).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *ELearningUserRepository) GetUsersByIDs(tx *gorm.DB, userIDs []uuid.UUID) ([]*entity.ELearningUser, error) {
	var users []*entity.ELearningUser
	err := tx.Preload("Team").
		Where("elearning_user_id IN ?", userIDs).
		Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *ELearningUserRepository) GetELearningRoleByName(tx *gorm.DB, roleName string) (*entity.ELearningRole, error) {
	var role entity.ELearningRole
	err := tx.Where("role_name = ?", roleName).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *ELearningUserRepository) GetELearningRole(tx *gorm.DB, param model.UserParam) (*entity.ELearningRole, error) {
	var role entity.ELearningRole
	err := tx.Where("role_id = ?", param.RoleID).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *ELearningUserRepository) UpdateELearningUser(tx *gorm.DB, user *entity.ELearningUser) error {
	err := tx.Save(user).Error
	if err != nil {
		return err
	}
	return nil
}
