package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ICourseRepository interface {
	CreateCourse(tx *gorm.DB, course *entity.Course) error
	GetCourseByEnrollmentCode(tx *gorm.DB, enrollmentCode string) (*entity.Course, error)
	AssignTeacherToCourse(tx *gorm.DB, courseID, teacherID uuid.UUID) error
	GetAllCourse(tx *gorm.DB, page, perPage int, search string) ([]*entity.Course, int, error)
	CountEnrolledStudents(tx *gorm.DB, courseID uuid.UUID) (int, error)
	IsUserEnrolled(tx *gorm.DB, courseID, userID uuid.UUID) (bool, error)
	GetCourseProgress(tx *gorm.DB, courseID, userID uuid.UUID) (float64, error)
	EnrollStudent(tx *gorm.DB, courseID, userID uuid.UUID) error
	GetMyEnrolledCourses(tx *gorm.DB, userID uuid.UUID) ([]*entity.Course, error)
	GetCourseTeachers(tx *gorm.DB, courseID uuid.UUID) ([]*entity.ELearningUser, error)
	GetCourseParticipants(tx *gorm.DB, courseID uuid.UUID, limit int) ([]*entity.ELearningUser, int, error)
	GetCourse(tx *gorm.DB, param model.GetCourse) (*entity.Course, error)
	GetTeachingCourses(tx *gorm.DB, teacherID uuid.UUID) ([]*entity.Course, error)
	IsUserTeaching(tx *gorm.DB, courseID, userID uuid.UUID) (bool, error)
	UpdateCourse(tx *gorm.DB, course *entity.Course) error
	DeleteCourse(tx *gorm.DB, courseID uuid.UUID) error
	GetEnrolledStudents(tx *gorm.DB, courseID uuid.UUID, page, perPage int) ([]*entity.ELearningUser, int, error)
	GetEnrollmentDate(tx *gorm.DB, courseID, studentID uuid.UUID) (time.Time, error)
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

func (r *CourseRepository) GetAllCourse(tx *gorm.DB, page, perPage int, search string) ([]*entity.Course, int, error) {
	var (
		courses []*entity.Course
		total   int64
	)

	query := tx.Model(&entity.Course{})

	if search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	err = query.Order("created_at DESC").
		Limit(perPage).
		Offset(offset).
		Find(&courses).
		Error
	if err != nil {
		return nil, 0, err
	}

	return courses, int(total), nil
}

func (r *CourseRepository) CountEnrolledStudents(tx *gorm.DB, courseID uuid.UUID) (int, error) {
	var count int64
	err := tx.Table("course_enrollment").
		Where("course_id = ?", courseID).
		Count(&count).
		Error
	if err != nil {
		return 0, err
	}

	return int(count), nil
}

func (r *CourseRepository) IsUserEnrolled(tx *gorm.DB, courseID, userID uuid.UUID) (bool, error) {
	var count int64
	err := tx.Table("course_enrollment").
		Where("course_id = ? AND elearning_user_id = ?", courseID, userID).
		Count(&count).
		Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *CourseRepository) GetCourseProgress(tx *gorm.DB, courseID, userID uuid.UUID) (float64, error) {
	var totalContent int64

	err := tx.Table("contents").Joins("JOIN topics ON contents.topic_id = topics.topic_id").
		Where("topics.course_id = ?", courseID).
		Count(&totalContent).
		Error
	if err != nil || totalContent == 0 {
		return 0, err
	}

	var completedContent int64
	err = tx.Table("content_progresses").
		Joins("JOIN contents ON content_progresses.content_id = contents.content_id").
		Joins("JOIN topics ON contents.topic_id = topics.topic_id").
		Where("topics.course_id = ? AND content_progresses.elearning_user_id = ? AND content_progresses.is_completed = ?",
			courseID, userID, true).
		Count(&completedContent).Error

	if err != nil {
		return 0, err
	}

	progress := (float64(completedContent) / float64(totalContent)) * 100

	return progress, nil
}

func (r *CourseRepository) EnrollStudent(tx *gorm.DB, courseID, userID uuid.UUID) error {
	err := tx.Model(&entity.ELearningUser{ElearningUserID: userID}).
		Association("EnrolledCourses").
		Append(&entity.Course{CourseID: courseID})
	if err != nil {
		return err
	}

	return nil
}

func (r *CourseRepository) GetMyEnrolledCourses(tx *gorm.DB, userID uuid.UUID) ([]*entity.Course, error) {
	var courses []*entity.Course
	err := tx.Table("courses").
		Joins("JOIN course_enrollment ON courses.course_id = course_enrollment.course_id").
		Where("course_enrollment.elearning_user_id = ?", userID).
		Order("courses.created_at DESC").
		Find(&courses).Error
	if err != nil {
		return nil, err
	}

	return courses, nil
}

func (r *CourseRepository) GetCourse(tx *gorm.DB, param model.GetCourse) (*entity.Course, error) {
	var course *entity.Course
	err := tx.Where(&param).First(&course).Error
	if err != nil {
		return nil, err
	}

	return course, nil
}

func (r *CourseRepository) GetCourseTeachers(tx *gorm.DB, courseID uuid.UUID) ([]*entity.ELearningUser, error) {
	var teachers []*entity.ELearningUser
	err := tx.Table("e_learning_users").
		Joins("JOIN course_teaching ON e_learning_users.elearning_user_id = course_teaching.elearning_user_id").
		Where("course_teaching.course_id = ?", courseID).
		Find(&teachers).Error
	if err != nil {
		return nil, err
	}

	return teachers, nil
}

func (r *CourseRepository) GetCourseParticipants(tx *gorm.DB, courseID uuid.UUID, limit int) ([]*entity.ELearningUser, int, error) {
	var participants []*entity.ELearningUser
	var total int64

	tx.Table("e_learning_users").
		Joins("JOIN course_enrollment ON e_learning_users.elearning_user_id = course_enrollment.elearning_user_id").
		Where("course_enrollment.course_id = ?", courseID).
		Count(&total)

	query := tx.Table("e_learning_users").
		Joins("JOIN course_enrollment ON e_learning_users.elearning_user_id = course_enrollment.elearning_user_id").
		Where("course_enrollment.course_id = ?", courseID)

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&participants).Error
	if err != nil {
		return nil, 0, err
	}

	return participants, int(total), nil
}

func (r *CourseRepository) GetTeachingCourses(tx *gorm.DB, teacherID uuid.UUID) ([]*entity.Course, error) {
	var courses []*entity.Course
	err := tx.Table("courses").
		Joins("JOIN course_teaching ON courses.course_id = course_teaching.course_id").
		Where("course_teaching.elearning_user_id = ?", teacherID).
		Order("courses.created_at DESC").
		Find(&courses).Error
	if err != nil {
		return nil, err
	}

	return courses, nil
}

func (r *CourseRepository) IsUserTeaching(tx *gorm.DB, courseID, userID uuid.UUID) (bool, error) {
	var count int64
	err := tx.Table("course_teaching").
		Where("course_id = ? AND elearning_user_id = ?", courseID, userID).
		Count(&count).
		Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *CourseRepository) UpdateCourse(tx *gorm.DB, course *entity.Course) error {
	err := tx.Save(course).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *CourseRepository) DeleteCourse(tx *gorm.DB, courseID uuid.UUID) error {
	err := tx.Exec("DELETE FROM course_enrollment WHERE course_id = ?", courseID).Error
	if err != nil {
		return err
	}

	err = tx.Exec("DELETE FROM course_teaching WHERE course_id = ?", courseID).Error
	if err != nil {
		return err
	}

	err = tx.Delete(&entity.Course{}, courseID).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *CourseRepository) GetEnrolledStudents(tx *gorm.DB, courseID uuid.UUID, page, perPage int) ([]*entity.ELearningUser, int, error) {
	var total int64
	var students []*entity.ELearningUser

	err := tx.Table("course_enrollment").
		Where("course_id = ?", courseID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	err = tx.Table("e_learning_users").
		Select("e_learning_users.*").
		Joins("JOIN course_enrollment ON e_learning_users.elearning_user_id = course_enrollment.elearning_user_id").
		Where("course_enrollment.course_id = ?", courseID).
		Preload("Team.TeamMembers").
		Order("course_enrollment.created_at DESC").
		Limit(perPage).
		Offset(offset).
		Find(&students).Error
	if err != nil {
		return nil, 0, err
	}

	return students, int(total), nil
}

func (r *CourseRepository) GetEnrollmentDate(tx *gorm.DB, courseID, studentID uuid.UUID) (time.Time, error) {
	var enrollment entity.CourseEnrollment

	err := tx.Where("course_id = ? AND elearning_user_id = ?", courseID, studentID).
		First(&enrollment).Error
	if err != nil {
		return time.Time{}, err
	}

	return enrollment.CreatedAt, nil
}
