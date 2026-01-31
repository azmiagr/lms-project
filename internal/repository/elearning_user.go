package repository

import (
	"stuudi/entity"
	"stuudi/model"
	"stuudi/pkg/constant"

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
	GetElearningUserByName(tx *gorm.DB, name string) ([]*entity.ELearningUser, error)
	GetUserByNameAndSchool(tx *gorm.DB, firstName, schoolName string) (*entity.ELearningUser, error)
	EnrollUserToCourse(tx *gorm.DB, userID, courseID uuid.UUID) error
	UnenrollUserFromCourse(tx *gorm.DB, userID, courseID uuid.UUID) error
	GetNextUserSequence(tx *gorm.DB) (int, error)
	GetByUsernameOrEmail(tx *gorm.DB, identifier string) (*entity.ELearningUser, error)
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

func (r *ELearningUserRepository) GetElearningUserByName(tx *gorm.DB, name string) ([]*entity.ELearningUser, error) {
	var users []*entity.ELearningUser
	err := tx.Where("first_name LIKE ? OR last_name LIKE ?", "%"+name+"%", "%"+name+"%").Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *ELearningUserRepository) EnrollUserToCourse(tx *gorm.DB, userID, courseID uuid.UUID) error {
	err := tx.Create(&entity.CourseEnrollment{
		ElearningUserID: userID,
		CourseID:        courseID,
	}).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ELearningUserRepository) GetUserByNameAndSchool(tx *gorm.DB, firstName, schoolName string) (*entity.ELearningUser, error) {
	var user entity.ELearningUser
	err := tx.Joins("JOIN schools ON schools.school_id = e_learning_users.school_id").
		Where("e_learning_users.first_name = ? AND schools.name = ?", firstName, schoolName).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *ELearningUserRepository) UnenrollUserFromCourse(tx *gorm.DB, userID, courseID uuid.UUID) error {
	err := tx.Delete(&entity.CourseEnrollment{
		ElearningUserID: userID,
		CourseID:        courseID,
	}).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ELearningUserRepository) GetNextUserSequence(tx *gorm.DB) (int, error) {
	var count int64
	err := tx.Model(&entity.ELearningUser{}).
		Where("role_id = ?", constant.RoleStudent).
		Count(&count).Error
	return int(count) + 1, err
}

func (r *ELearningUserRepository) GetByUsernameOrEmail(tx *gorm.DB, identifier string) (*entity.ELearningUser, error) {
	var user entity.ELearningUser
	err := tx.Where("LOWER(username) = LOWER(?) OR LOWER(email) = LOWER(?)", identifier, identifier).
		First(&user).Error

	if err != nil {
		return nil, err
	}

	return &user, nil
}
