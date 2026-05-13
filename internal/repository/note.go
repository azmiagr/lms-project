package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type INoteRepository interface {
	CreateNote(tx *gorm.DB, note *entity.Note) error
	GetNoteByID(tx *gorm.DB, noteID, userID uuid.UUID) (*entity.Note, error)
	GetNotesByTopic(tx *gorm.DB, topicID, userID uuid.UUID) ([]*entity.Note, error)
	GetNotesByCourse(tx *gorm.DB, courseID, userID uuid.UUID) ([]*model.NoteSummary, error)
	UpdateNote(tx *gorm.DB, note *entity.Note) error
	DeleteNote(tx *gorm.DB, noteID, userID uuid.UUID) error
}

type NoteRepository struct {
	db *gorm.DB
}

func NewNoteRepository(db *gorm.DB) INoteRepository {
	return &NoteRepository{db: db}
}

func (r *NoteRepository) CreateNote(tx *gorm.DB, note *entity.Note) error {
	err := tx.Create(note).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *NoteRepository) GetNoteByID(tx *gorm.DB, noteID, userID uuid.UUID) (*entity.Note, error) {
	var note entity.Note
	err := tx.Where("note_id = ? AND elearning_user_id = ?", noteID, userID).First(&note).Error
	if err != nil {
		return nil, err
	}
	return &note, nil
}

func (r *NoteRepository) GetNotesByTopic(tx *gorm.DB, topicID, userID uuid.UUID) ([]*entity.Note, error) {
	var notes []*entity.Note
	err := tx.Where("topic_id = ? AND elearning_user_id = ?", topicID, userID).
		Order("created_at DESC").
		Find(&notes).Error
	if err != nil {
		return nil, err
	}
	return notes, nil
}

func (r *NoteRepository) UpdateNote(tx *gorm.DB, note *entity.Note) error {
	err := tx.Save(note).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *NoteRepository) DeleteNote(tx *gorm.DB, noteID, userID uuid.UUID) error {
	err := tx.Where("note_id = ? AND elearning_user_id = ?", noteID, userID).Delete(&entity.Note{}).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *NoteRepository) GetNotesByCourse(tx *gorm.DB, courseID, userID uuid.UUID) ([]*model.NoteSummary, error) {
	var notes []*model.NoteSummary
	err := tx.Table("notes").
		Select("notes.note_id, notes.title, notes.topic_id, topics.name as topic_name").
		Joins("JOIN topics ON topics.topic_id = notes.topic_id").
		Where("topics.course_id = ? AND notes.elearning_user_id = ?", courseID, userID).
		Order("topics.sequence ASC, notes.created_at DESC").
		Scan(&notes).Error

	if err != nil {
		return nil, err
	}

	return notes, nil
}
