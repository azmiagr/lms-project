package service

import (
	"math/rand"
	"stuudi/entity"
	"stuudi/internal/repository"
	"stuudi/model"
	"stuudi/pkg/database/mariadb"
	apperrors "stuudi/pkg/errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IExamService interface {
	CreateExam(teacherID, courseID uuid.UUID, param *model.CreateExamRequest) (*model.ExamResponse, error)
}

type ExamService struct {
	db         *gorm.DB
	examRepo   repository.IExamRepository
	courseRepo repository.ICourseRepository
}

func NewExamService(examRepo repository.IExamRepository, courseRepo repository.ICourseRepository) IExamService {
	return &ExamService{
		db:         mariadb.Connection,
		examRepo:   examRepo,
		courseRepo: courseRepo,
	}
}

func (s *ExamService) CreateExam(teacherID, courseID uuid.UUID, param *model.CreateExamRequest) (*model.ExamResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
		CourseID: courseID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("course not found")
		}
		return nil, apperrors.InternalServer("failed to get course")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, course.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("user is not teaching this course")
	}

	existingExam, err := s.examRepo.GetExamByCourseID(tx, courseID)
	if err == nil && existingExam != nil {
		return nil, apperrors.Conflict("exam already exists for this course")
	}

	if param.StartTime != nil && param.EndTime != nil {
		if param.EndTime.Before(*param.StartTime) {
			return nil, apperrors.BadRequest("end_time must be after start_time")
		}
	}

	examCode, err := s.generateExamCode(tx)
	if err != nil {
		return nil, err
	}

	maxAttempts := 1
	if param.MaxAttempts != nil {
		maxAttempts = *param.MaxAttempts
	}

	exam := &entity.Exam{
		ExamID:       uuid.New(),
		CourseID:     courseID,
		Title:        param.Title,
		Description:  *param.Description,
		ExamCode:     examCode,
		Duration:     param.Duration,
		PassingScore: param.PassingScore,
		StartTime:    param.StartTime,
		EndTime:      param.EndTime,
		MaxAttempts:  maxAttempts,
	}

	err = s.examRepo.CreateExam(tx, exam)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create exam")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.ExamResponse{
		ExamID:       exam.ExamID,
		CourseID:     exam.CourseID,
		Title:        exam.Title,
		Description:  &exam.Description,
		ExamCode:     exam.ExamCode,
		Duration:     exam.Duration,
		PassingScore: float64(exam.PassingScore),
		StartTime:    exam.StartTime,
		EndTime:      exam.EndTime,
		MaxAttempts:  exam.MaxAttempts,
		CreatedAt:    exam.CreatedAt,
		UpdatedAt:    exam.UpdatedAt,
	}, nil
}

func (s *ExamService) generateExamCode(tx *gorm.DB) (string, error) {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const codeLength = 6

	rand.Seed(time.Now().UnixNano())

	for attempts := 0; attempts < 10; attempts++ {
		code := make([]byte, codeLength)
		for i := range code {
			code[i] = charset[rand.Intn(len(charset))]
		}

		examCode := string(code)

		_, err := s.examRepo.GetExam(tx, model.ExamParam{
			ExamCode: examCode,
		})
		if err == gorm.ErrRecordNotFound {
			return examCode, nil
		}
	}

	return "", apperrors.InternalServer("failed to generate unique exam code")
}
