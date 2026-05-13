package repository

import (
	"github.com/azmiagr/lms-project/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IQuizAnswerRepository interface {
	CreateAnswer(tx *gorm.DB, answer *entity.QuizAnswer) error
	UpdateAnswer(tx *gorm.DB, answer *entity.QuizAnswer) error
	GetAnswerByAttemptAndQuestion(tx *gorm.DB, attemptID, questionID uuid.UUID) (*entity.QuizAnswer, error)
	GetAnswersByAttemptID(tx *gorm.DB, attemptID uuid.UUID) ([]*entity.QuizAnswer, error)
	ClearAnswer(tx *gorm.DB, attemptID, questionID uuid.UUID) error
}

type QuizAnswerRepository struct {
	db *gorm.DB
}

func NewQuizAnswerRepository(db *gorm.DB) IQuizAnswerRepository {
	return &QuizAnswerRepository{db: db}
}

func (r *QuizAnswerRepository) CreateAnswer(tx *gorm.DB, answer *entity.QuizAnswer) error {
	err := tx.Create(answer).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *QuizAnswerRepository) UpdateAnswer(tx *gorm.DB, answer *entity.QuizAnswer) error {
	err := tx.Save(answer).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *QuizAnswerRepository) GetAnswerByAttemptAndQuestion(tx *gorm.DB, attemptID, questionID uuid.UUID) (*entity.QuizAnswer, error) {
	var answer entity.QuizAnswer
	err := tx.Where("attempt_id = ? AND question_id = ?", attemptID, questionID).
		First(&answer).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &answer, nil
}

func (r *QuizAnswerRepository) GetAnswersByAttemptID(tx *gorm.DB, attemptID uuid.UUID) ([]*entity.QuizAnswer, error) {
	var answers []*entity.QuizAnswer
	err := tx.Where("attempt_id = ?", attemptID).Find(&answers).Error
	if err != nil {
		return nil, err
	}
	return answers, nil
}

func (r *QuizAnswerRepository) ClearAnswer(tx *gorm.DB, attemptID, questionID uuid.UUID) error {
	err := tx.Where("attempt_id = ? AND question_id = ?", attemptID, questionID).Delete(&entity.QuizAnswer{}).Error
	if err != nil {
		return err
	}
	return nil
}
