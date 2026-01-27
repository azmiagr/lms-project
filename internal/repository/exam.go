package repository

import (
	"stuudi/entity"
	"stuudi/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IExamRepository interface {
	CreateExam(tx *gorm.DB, exam *entity.Exam) error
	CreateExamAttempt(tx *gorm.DB, attempt *entity.ExamAttempt) error
	GetExam(tx *gorm.DB, param model.ExamParam) (*entity.Exam, error)
	GetExamByCourseID(tx *gorm.DB, courseID uuid.UUID) (*entity.Exam, error)
	GetUserExamAttempt(tx *gorm.DB, examID, userID uuid.UUID) (*entity.ExamAttempt, error)
	UpdateExam(tx *gorm.DB, exam *entity.Exam) error
	DeleteExam(tx *gorm.DB, examID uuid.UUID) error
	CountActiveAttempts(tx *gorm.DB, examID uuid.UUID) (int64, error)
	CountUserExamAttempts(tx *gorm.DB, examID, userID uuid.UUID) (int, error)
	GetExamAttempts(tx *gorm.DB, examID uuid.UUID) ([]*entity.ExamAttempt, error)
	GetActiveExamAttempt(tx *gorm.DB, examID, userID uuid.UUID) (*entity.ExamAttempt, error)
	GetExamAttempt(tx *gorm.DB, attemptID uuid.UUID) (*entity.ExamAttempt, error)
	UpdateExamAttempt(tx *gorm.DB, attempt *entity.ExamAttempt) error
	GetUserExamAttempts(tx *gorm.DB, userID uuid.UUID) ([]*entity.ExamAttempt, error)
	DisqualifyExamAttempt(tx *gorm.DB, attemptID uuid.UUID, reason string) error
	RecordTabSwitch(tx *gorm.DB, attemptID, userID uuid.UUID) (*entity.ExamAttempt, error)
}

type ExamRepository struct {
	db *gorm.DB
}

func NewExamRepository(db *gorm.DB) IExamRepository {
	return &ExamRepository{db: db}
}

func (r *ExamRepository) CreateExam(tx *gorm.DB, exam *entity.Exam) error {
	err := tx.Create(exam).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ExamRepository) CreateExamAttempt(tx *gorm.DB, attempt *entity.ExamAttempt) error {
	err := tx.Create(attempt).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ExamRepository) UpdateExam(tx *gorm.DB, exam *entity.Exam) error {
	err := tx.Save(exam).Error
	if err != nil {
		return err
	}

	return nil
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

func (r *ExamRepository) GetExam(tx *gorm.DB, param model.ExamParam) (*entity.Exam, error) {
	var exam *entity.Exam
	err := tx.Where(&param).First(&exam).Error
	if err != nil {
		return nil, err
	}

	return exam, nil
}

func (r *ExamRepository) DeleteExam(tx *gorm.DB, examID uuid.UUID) error {
	err := tx.Where("exam_id = ?", examID).Delete(&entity.Exam{}).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ExamRepository) CountActiveAttempts(tx *gorm.DB, examID uuid.UUID) (int64, error) {
	var count int64
	err := tx.Model(&entity.ExamAttempt{}).
		Where("exam_id = ? AND submitted_at IS NULL", examID).
		Count(&count).Error
	return count, err
}

func (r *ExamRepository) CountUserExamAttempts(tx *gorm.DB, examID, userID uuid.UUID) (int, error) {
	var count int64
	err := tx.Model(&entity.ExamAttempt{}).
		Where("exam_id = ? AND elearning_user_id = ?", examID, userID).
		Count(&count).Error
	return int(count), err
}

func (r *ExamRepository) GetExamAttempts(tx *gorm.DB, examID uuid.UUID) ([]*entity.ExamAttempt, error) {
	var attempts []*entity.ExamAttempt
	err := tx.Where("exam_id = ?", examID).Order("started_at DESC").Find(&attempts).Error
	if err != nil {
		return nil, err
	}

	return attempts, nil
}

func (r *ExamRepository) GetActiveExamAttempt(tx *gorm.DB, examID, userID uuid.UUID) (*entity.ExamAttempt, error) {
	var attempt entity.ExamAttempt
	err := tx.Where("exam_id = ? AND elearning_user_id = ? AND submitted_at IS NULL", examID, userID).
		First(&attempt).Error
	return &attempt, err
}

func (r *ExamRepository) GetExamAttempt(tx *gorm.DB, attemptID uuid.UUID) (*entity.ExamAttempt, error) {
	var attempt entity.ExamAttempt
	err := tx.Where("attempt_id = ?", attemptID).First(&attempt).Error
	if err != nil {
		return nil, err
	}

	return &attempt, nil
}

func (r *ExamRepository) UpdateExamAttempt(tx *gorm.DB, attempt *entity.ExamAttempt) error {
	err := tx.Save(attempt).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *ExamRepository) GetUserExamAttempts(tx *gorm.DB, userID uuid.UUID) ([]*entity.ExamAttempt, error) {
	var attempts []*entity.ExamAttempt
	err := tx.Where("elearning_user_id = ?", userID).
		Order("started_at DESC").
		Find(&attempts).Error
	return attempts, err
}

func (r *ExamRepository) RecordTabSwitch(tx *gorm.DB, attemptID, userID uuid.UUID) (*entity.ExamAttempt, error) {
	var attempt *entity.ExamAttempt
	err := tx.Where("attempt_id = ? AND elearning_user_id = ?", attemptID, userID).
		First(&attempt).Error
	if err != nil {
		return nil, err
	}

	attempt.TabSwitches++

	if attempt.LiveRemaining > 0 {
		attempt.LiveRemaining--
	}

	if attempt.LiveRemaining <= 0 && !attempt.IsDisqualified {
		now := time.Now()
		reason := "Exceeded maximum tab switches"
		attempt.IsDisqualified = true
		attempt.DisqualifiedAt = &now
		attempt.DisqualificationReason = reason
	}

	err = tx.Save(attempt).Error
	if err != nil {
		return nil, err
	}

	return attempt, nil
}

func (r *ExamRepository) DisqualifyExamAttempt(tx *gorm.DB, attemptID uuid.UUID, reason string) error {
	now := time.Now()
	zero := 0.0

	return tx.Model(&entity.ExamAttempt{}).
		Where("attempt_id = ?", attemptID).
		Updates(map[string]interface{}{
			"is_disqualified":         true,
			"disqualified_at":         now,
			"disqualification_reason": reason,
			"status":                  "submitted",
			"submitted_at":            now,
			"score":                   &zero,
		}).Error
}
