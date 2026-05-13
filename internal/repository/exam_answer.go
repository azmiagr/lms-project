package repository

import (
	"github.com/azmiagr/lms-project/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IExamAnswerRepository interface {
	CreateExamAnswer(tx *gorm.DB, answer *entity.ExamAnswer) error
	UpdateExamAnswer(tx *gorm.DB, answer *entity.ExamAnswer) error
	GetAnswerByAttemptAndQuestion(tx *gorm.DB, attemptID uuid.UUID, questionID uuid.UUID) (*entity.ExamAnswer, error)
	GetAnswersByAttemptID(tx *gorm.DB, attemptID uuid.UUID) ([]*entity.ExamAnswer, error)
	ClearAnswer(tx *gorm.DB, attemptID, questionID uuid.UUID) error
}

type ExamAnswerRepository struct {
	db *gorm.DB
}

func NewExamAnswerRepository(db *gorm.DB) IExamAnswerRepository {
	return &ExamAnswerRepository{db: db}
}

func (r *ExamAnswerRepository) CreateExamAnswer(tx *gorm.DB, answer *entity.ExamAnswer) error {
	err := tx.Create(answer).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ExamAnswerRepository) UpdateExamAnswer(tx *gorm.DB, answer *entity.ExamAnswer) error {
	err := tx.Save(answer).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *ExamAnswerRepository) GetAnswerByAttemptAndQuestion(tx *gorm.DB, attemptID uuid.UUID, questionID uuid.UUID) (*entity.ExamAnswer, error) {
	var answer *entity.ExamAnswer
	err := tx.Where("attempt_id = ? AND question_id = ?", attemptID, questionID).First(&answer).Error
	if err != nil {
		return nil, err
	}
	return answer, nil
}

func (r *ExamAnswerRepository) GetAnswersByAttemptID(tx *gorm.DB, attemptID uuid.UUID) ([]*entity.ExamAnswer, error) {
	var answers []*entity.ExamAnswer
	err := tx.Where("attempt_id = ?", attemptID).Find(&answers).Error
	if err != nil {
		return nil, err
	}
	return answers, nil
}

func (r *ExamAnswerRepository) ClearAnswer(tx *gorm.DB, attemptID, questionID uuid.UUID) error {
	err := tx.Where("attempt_id = ? AND question_id = ?", attemptID, questionID).Delete(&entity.ExamAnswer{}).Error
	if err != nil {
		return err
	}
	return nil
}
