package repository

import (
	"stuudi/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ICourseRepository interface {
	CreateCourse(tx *gorm.DB, course *entity.Course) error
	GetCourseByEnrollmentCode(tx *gorm.DB, enrollmentCode string) (*entity.Course, error)
	AssignTeacherToCourse(tx *gorm.DB, courseID, teacherID uuid.UUID) error
}

type CourseRepository struct {
	db *gorm.DB
}

func NewCourseRepository(db *gorm.DB) ICourseRepository {
	return &CourseRepository{db: db}
}

func (r *CourseRepository) CreateCourse(tx *gorm.DB, course *entity.Course) error {
	err := tx.Create(course).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *CourseRepository) GetCourseByEnrollmentCode(tx *gorm.DB, enrollmentCode string) (*entity.Course, error) {
	var course *entity.Course
	err := tx.Where("enrollment_code = ?", enrollmentCode).First(&course).Error
	if err != nil {
		return nil, err
	}

	return course, nil
}

func (r *CourseRepository) AssignTeacherToCourse(tx *gorm.DB, courseID, teacherID uuid.UUID) error {
	err := tx.Model(&entity.ELearningUser{ElearningUserID: teacherID}).
		Association("TeachingCourses").
		Append(&entity.Course{CourseID: courseID})
	if err != nil {
		return err
	}

	return nil
}
