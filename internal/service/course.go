package service

import (
	"mime/multipart"
	"stuudi/entity"
	"stuudi/internal/repository"
	"stuudi/model"
	"stuudi/pkg/database/mariadb"
	apperrors "stuudi/pkg/errors"
	"stuudi/pkg/supabase"
	"stuudi/pkg/utils"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ICourseService interface {
	CreateCourse(userID uuid.UUID, param *model.CreateCourseRequest, file *multipart.FileHeader) (*model.CourseResponse, error)
	BrowseCourses(userID uuid.UUID, param *model.BrowseCourseRequest) (*model.BrowseCourseResponse, error)
	EnrollCourse(userID uuid.UUID, param *model.EnrollCourseRequest) (*model.EnrollCourseResponse, error)
	GetMyEnrolledCourses(userID uuid.UUID) (*model.MyEnrolledCourseResponse, error)
}

type CourseService struct {
	db         *gorm.DB
	supabase   supabase.Interface
	courseRepo repository.ICourseRepository
}

func NewCourseService(courseRepo repository.ICourseRepository, supabase supabase.Interface) ICourseService {
	return &CourseService{
		db:         mariadb.Connection,
		courseRepo: courseRepo,
		supabase:   supabase,
	}
}

func (s *CourseService) CreateCourse(userID uuid.UUID, param *model.CreateCourseRequest, file *multipart.FileHeader) (*model.CourseResponse, error) {
	imageURL, err := s.supabase.UploadFile(file)
	if err != nil {
		return nil, apperrors.InternalServer("failed to upload file")
	}

	tx := s.db.Begin()
	defer tx.Rollback()

	var code string
	for {
		code = utils.GenerateEnrollmentCode()

		_, err := s.courseRepo.GetCourseByEnrollmentCode(tx, code)
		if err == gorm.ErrRecordNotFound {
			break
		}
	}

	course := &entity.Course{
		CourseID:       uuid.New(),
		Name:           param.Name,
		Description:    param.Description,
		EnrollmentCode: code,
		ImageURL:       imageURL,
	}

	err = s.courseRepo.CreateCourse(tx, course)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create course")
	}

	err = s.courseRepo.AssignTeacherToCourse(tx, course.CourseID, userID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to assign teacher to course")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.CourseResponse{
		CourseID:       course.CourseID,
		Name:           course.Name,
		Description:    course.Description,
		ImageURL:       course.ImageURL,
		EnrollmentCode: course.EnrollmentCode,
		CreatedAt:      course.CreatedAt,
	}, nil
}

func (s *CourseService) BrowseCourses(userID uuid.UUID, param *model.BrowseCourseRequest) (*model.BrowseCourseResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	if param.Page < 1 {
		param.Page = 1
	}

	if param.PerPage < 1 {
		param.PerPage = 20
	}

	if param.PerPage > 100 {
		param.PerPage = 100
	}

	courses, total, err := s.courseRepo.GetAllCourse(tx, param.Page, param.PerPage, param.Search)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get courses")
	}

	var courseCards []model.CourseCard
	for _, course := range courses {
		studentCount, err := s.courseRepo.CountEnrolledStudents(tx, course.CourseID)
		if err != nil {
			studentCount = 0
		}

		isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, course.CourseID, userID)
		if err != nil {
			isEnrolled = false
		}

		var progressPercentage *float64
		if isEnrolled {
			progress, err := s.courseRepo.GetCourseProgress(tx, course.CourseID, userID)
			if err == nil {
				progressPercentage = &progress
			}
		}

		courseCards = append(courseCards, model.CourseCard{
			CourseID:           course.CourseID,
			Name:               course.Name,
			Description:        course.Description,
			ImageURL:           course.ImageURL,
			EnrollmentCode:     course.EnrollmentCode,
			StudentCount:       studentCount,
			IsEnrolled:         isEnrolled,
			ProgressPercentage: progressPercentage,
			CreatedAt:          course.CreatedAt,
		})
	}

	totalPages := (total + param.PerPage - 1) / param.PerPage

	return &model.BrowseCourseResponse{
		Courses: courseCards,
		Pagination: model.PaginationMetadata{
			CurrentPage: param.Page,
			PerPage:     param.PerPage,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil

}

func (s *CourseService) EnrollCourse(userID uuid.UUID, param *model.EnrollCourseRequest) (*model.EnrollCourseResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	if len(param.EnrollmentCode) != 6 {
		return nil, apperrors.BadRequest("enrollment code must be 6 characters")
	}

	course, err := s.courseRepo.GetCourseByEnrollmentCode(tx, param.EnrollmentCode)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("course not found")
		}
		return nil, apperrors.InternalServer("failed to get course by enrollment code")
	}

	isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, course.CourseID, userID)
	if err != nil {
		return nil, apperrors.InternalServer("failed co check enrollment status")
	}

	if isEnrolled {
		return nil, apperrors.BadRequest("user is already enrolled in this course")
	}

	err = s.courseRepo.EnrollStudent(tx, course.CourseID, userID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to enroll student")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.EnrollCourseResponse{
		CourseID:       course.CourseID,
		Name:           course.Name,
		Description:    course.Description,
		ImageURL:       course.ImageURL,
		EnrollmentCode: course.EnrollmentCode,
		EnrolledAt:     time.Now(),
	}, nil
}

func (s *CourseService) GetMyEnrolledCourses(userID uuid.UUID) (*model.MyEnrolledCourseResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	courses, err := s.courseRepo.GetMyEnrolledCourses(tx, userID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get enrolled courses")
	}

	var enrolledCourses []model.EnrolledCourseCard
	for _, course := range courses {
		progressPercentage, err := s.courseRepo.GetCourseProgress(tx, course.CourseID, userID)
		if err != nil {
			progressPercentage = 0
		}

		isCompleted := progressPercentage >= 100

		enrolledCourses = append(enrolledCourses, model.EnrolledCourseCard{
			CourseID:           course.CourseID,
			Name:               course.Name,
			Description:        course.Description,
			ImageURL:           course.ImageURL,
			ProgressPercentage: progressPercentage,
			EnrolledAt:         course.CreatedAt,
			IsCompleted:        isCompleted,
		})
	}

	return &model.MyEnrolledCourseResponse{
		Courses: enrolledCourses,
		Total:   len(enrolledCourses),
	}, nil
}
