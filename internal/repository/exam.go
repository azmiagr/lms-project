package repository

import (
	"stuudi/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IExamRepository interface {
	GetExamByCourseID(tx *gorm.DB, courseID uuid.UUID) (*entity.Exam, error)
	GetUserExamAttempt(tx *gorm.DB, examID, userID uuid.UUID) (*entity.ExamAttempt, error)
}

type ExamRepository struct {
	db *gorm.DB
}

func NewExamRepository(db *gorm.DB) IExamRepository {
	return &ExamRepository{db: db}
}

func (r *ExamRepository) GetExamByCourseID(tx *gorm.DB, courseID uuid.UUID) (*entity.Exam, error) {
	var exam *entity.Exam
	err := tx.Where("course_id = ?", courseID).First(&exam).Error
	if err != nil {
		return nil, err
	}

	return exam, nil
}

func (r *ExamRepository) GetUserExamAttempt(tx *gorm.DB, examID, userID uuid.UUID) (*entity.ExamAttempt, error) {
	var attempt entity.ExamAttempt

	err := tx.Where("exam_id = ? AND elearning_user_id = ?", examID, userID).
		Order("created_at DESC").
		First(&attempt).Error
	return &attempt, err
}
