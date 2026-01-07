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

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ICourseService interface {
	CreateCourse(userID uuid.UUID, param *model.CreateCourseRequest, file *multipart.FileHeader) (*model.CourseResponse, error)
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
