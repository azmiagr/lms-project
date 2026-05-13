package service

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	apperrors "github.com/azmiagr/lms-project/pkg/errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type INoteService interface {
	CreateNote(userID, topicID uuid.UUID, req *model.CreateNoteRequest) (*model.CreateNoteResponse, error)
	GetTopicNotes(userID, topicID uuid.UUID) (*model.GetTopicNotesResponse, error)
	UpdateNote(userID, noteID uuid.UUID, req *model.UpdateNoteRequest) (*model.UpdateNoteResponse, error)
	DeleteNote(userID, noteID uuid.UUID) error
}

type NoteService struct {
	db                   *gorm.DB
	noteRepo             repository.INoteRepository
	topicRepo            repository.ITopicRepository
	courseRepo           repository.ICourseRepository
	courseEnrollmentRepo repository.ICourseRepository
}

func NewNoteService(
	noteRepo repository.INoteRepository,
	topicRepo repository.ITopicRepository,
	courseRepo repository.ICourseRepository,
) INoteService {
	return &NoteService{
		db:         mariadb.Connection,
		noteRepo:   noteRepo,
		topicRepo:  topicRepo,
		courseRepo: courseRepo,
	}
}

func (s *NoteService) CreateNote(userID, topicID uuid.UUID, req *model.CreateNoteRequest) (*model.CreateNoteResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: topicID})
	if err != nil {
		return nil, apperrors.NotFound("topic not found")
	}
	isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, topic.CourseID, userID)
	if err != nil || !isEnrolled {
		return nil, apperrors.Forbidden("you are not enrolled in this course")
	}

	note := &entity.Note{
		NoteID:          uuid.New(),
		TopicID:         topicID,
		ElearningUserID: userID,
		Title:           req.Title,
		Content:         req.Content,
	}

	err = s.noteRepo.CreateNote(tx, note)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create note")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.CreateNoteResponse{
		NoteID:    note.NoteID,
		TopicID:   note.TopicID,
		Title:     note.Title,
		Content:   note.Content,
		CreatedAt: note.CreatedAt,
	}, nil
}

func (s *NoteService) GetTopicNotes(userID, topicID uuid.UUID) (*model.GetTopicNotesResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: topicID})
	if err != nil {
		return nil, apperrors.NotFound("topic not found")
	}
	isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, topic.CourseID, userID)
	if err != nil || !isEnrolled {
		return nil, apperrors.Forbidden("you are not enrolled in this course")
	}
	notes, err := s.noteRepo.GetNotesByTopic(tx, topicID, userID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to fetch notes")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	noteItems := make([]model.NoteItem, len(notes))
	for i, note := range notes {
		noteItems[i] = model.NoteItem{
			NoteID:    note.NoteID,
			Title:     note.Title,
			Content:   note.Content,
			CreatedAt: note.CreatedAt,
			UpdatedAt: note.UpdatedAt,
		}
	}

	return &model.GetTopicNotesResponse{
		Notes: noteItems,
	}, nil
}

func (s *NoteService) UpdateNote(userID, noteID uuid.UUID, req *model.UpdateNoteRequest) (*model.UpdateNoteResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	note, err := s.noteRepo.GetNoteByID(tx, noteID, userID)
	if err != nil {
		return nil, apperrors.NotFound("note not found or you don't have permission")
	}

	if req.Title == nil && req.Content == nil {
		return nil, apperrors.BadRequest("at least one field (title or content) must be provided")
	}

	if req.Title != nil {
		note.Title = *req.Title
	}
	if req.Content != nil {
		note.Content = *req.Content
	}

	err = s.noteRepo.UpdateNote(tx, note)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update note")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.UpdateNoteResponse{
		NoteID:    note.NoteID,
		TopicID:   note.TopicID,
		Title:     note.Title,
		Content:   note.Content,
		UpdatedAt: note.UpdatedAt,
	}, nil

}

func (s *NoteService) DeleteNote(userID, noteID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	_, err := s.noteRepo.GetNoteByID(tx, noteID, userID)
	if err != nil {
		return apperrors.NotFound("note not found or you don't have permission")
	}
	err = s.noteRepo.DeleteNote(tx, noteID, userID)
	if err != nil {
		return apperrors.InternalServer("failed to delete note")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}
