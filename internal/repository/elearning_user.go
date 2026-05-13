package repository

import (
	"fmt"
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/constant"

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
	GetAllElearningUser(tx *gorm.DB) ([]*entity.ELearningUser, error)
	DeleteELearningUser(tx *gorm.DB, userID uuid.UUID) error
	RemoveTeacher(tx *gorm.DB, courseID, userID uuid.UUID) error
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

func (r *ELearningUserRepository) RemoveTeacher(tx *gorm.DB, courseID, userID uuid.UUID) error {
	err := tx.Delete(&entity.CourseTeaching{
		ElearningUserID: userID,
		CourseID:        courseID,
	}).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ELearningUserRepository) GetNextUserSequence(tx *gorm.DB) (int, error) {
	var maxUsername string
	err := tx.Model(&entity.ELearningUser{}).
		Where("role_id = ? AND username LIKE 'STU%'", constant.RoleStudent).
		Select("MAX(username)").
		Scan(&maxUsername).Error

	if err != nil {
		return 0, err
	}

	if maxUsername == "" {
		return 1, nil
	}

	var currentSequence int
	_, err = fmt.Sscanf(maxUsername, "STU%d", &currentSequence)
	if err != nil {
		var count int64
		err = tx.Model(&entity.ELearningUser{}).
			Where("role_id = ?", constant.RoleStudent).
			Count(&count).Error
		return int(count) + 1, err
	}

	return currentSequence + 1, nil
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

func (r *ELearningUserRepository) GetAllElearningUser(tx *gorm.DB) ([]*entity.ELearningUser, error) {
	var users []*entity.ELearningUser
	err := tx.Preload("Team.TeamMembers").Order("username ASC").Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *ELearningUserRepository) DeleteELearningUser(tx *gorm.DB, userID uuid.UUID) error {
	var activeQuizCount int64
	err := tx.Model(&entity.QuizAttempts{}).
		Where("elearning_user_id = ? AND finished_at IS NULL", userID).
		Count(&activeQuizCount).Error
	if err != nil {
		return err
	}

	if activeQuizCount > 0 {
		return gorm.ErrInvalidData
	}

	var activeExamCount int64
	err = tx.Model(&entity.ExamAttempt{}).
		Where("elearning_user_id = ? AND submitted_at IS NULL", userID).
		Count(&activeExamCount).Error
	if err != nil {
		return err
	}

	if activeExamCount > 0 {
		return gorm.ErrInvalidData
	}

	var user entity.ELearningUser
	err = tx.Preload("Team.TeamMembers").First(&user, "elearning_user_id = ?", userID).Error
	if err != nil {
		return err
	}

	if user.Team != nil {
		err = tx.Where("team_id = ?", user.Team.TeamID).Delete(&entity.TeamMember{}).Error
		if err != nil {
			return err
		}

		err = tx.Delete(&entity.Team{}, "team_id = ?", user.Team.TeamID).Error
		if err != nil {
			return err
		}
	}

	var quizAttempts []entity.QuizAttempts
	err = tx.Where("elearning_user_id = ?", userID).Find(&quizAttempts).Error
	if err != nil {
		return err
	}

	for _, attempt := range quizAttempts {
		err = tx.Where("attempt_id = ?", attempt.AttemptID).Delete(&entity.QuizAnswer{}).Error
		if err != nil {
			return err
		}
	}

	err = tx.Where("elearning_user_id = ?", userID).Delete(&entity.QuizAttempts{}).Error
	if err != nil {
		return err
	}

	var examAttempts []entity.ExamAttempt
	err = tx.Where("elearning_user_id = ?", userID).Find(&examAttempts).Error
	if err != nil {
		return err
	}

	for _, attempt := range examAttempts {
		err = tx.Where("attempt_id = ?", attempt.AttemptID).Delete(&entity.ExamAnswer{}).Error
		if err != nil {
			return err
		}
	}

	err = tx.Where("elearning_user_id = ?", userID).Delete(&entity.ExamAttempt{}).Error
	if err != nil {
		return err
	}

	err = tx.Where("elearning_user_id = ?", userID).Delete(&entity.ContentProgress{}).Error
	if err != nil {
		return err
	}

	err = tx.Exec("DELETE FROM course_enrollment WHERE elearning_user_id = ?", userID).Error
	if err != nil {
		return err
	}

	err = tx.Where("elearning_user_id = ?", userID).Delete(&entity.OtpCode{}).Error
	if err != nil {
		return err
	}

	err = tx.Delete(&entity.ELearningUser{}, "elearning_user_id = ?", userID).Error
	if err != nil {
		return err
	}

	return nil
}
