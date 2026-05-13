package service

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	apperrors "github.com/azmiagr/lms-project/pkg/errors"
	"github.com/azmiagr/lms-project/pkg/helper"
	"github.com/azmiagr/lms-project/pkg/supabase"
	"log"
	"mime/multipart"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IContentService interface {
	CreateContent(teacherID, topicID uuid.UUID, param *model.CreateContentRequest) (*model.ContentResponse, error)
	AddTextBlock(teacherID, contentID uuid.UUID, param *model.AddTextBlockRequest) (*model.TextBlockResponse, error)
	AddMediaBlock(teacherID, contentID uuid.UUID, file *multipart.FileHeader, param *model.AddMediaBlockRequest) (*model.MediaBlockResponse, error)
	AddQuizBlock(teacherID, contentID uuid.UUID, param *model.AddQuizBlockRequest) (*model.QuizBlockResponse, error)
	UpdateContent(teacherID, contentID uuid.UUID, param *model.UpdateContentRequest) (*model.UpdateContentResponse, error)
	DeleteContent(teacherID, contentID uuid.UUID) error
	ReorderBlocks(teacherID, contentID uuid.UUID, param *model.ReorderBlocksRequest) (*model.ReorderBlocksResponse, error)
	ReorderContents(teacherID, topicID uuid.UUID, param *model.ReorderContentsRequest) (*model.ReorderContentsResponse, error)
	UpdateTextBlock(teacherID, blockID uuid.UUID, param *model.UpdateTextBlockRequest) (*model.UpdateTextBlockResponse, error)
	UpdateMediaBlock(teacherID, blockID uuid.UUID, file *multipart.FileHeader, param *model.UpdateMediaBlockRequest) (*model.UpdateMediaBlockResponse, error)
	UpdateQuizBlock(teacherID, blockID uuid.UUID, param *model.UpdateQuizBlockRequest) (*model.UpdateQuizBlockResponse, error)
	DeleteBlock(teacherID, blockID uuid.UUID) error
	GetContentDetails(studentID, contentID uuid.UUID) (*model.GetContentDetailsResponse, error)
	AddQuestionToQuizBlock(teacherID, blockID uuid.UUID, param *model.AddQuestionRequest) (*model.AddQuestionResponse, error)
	MarkContentComplete(studentID, contentID uuid.UUID) (*model.MarkCompleteResponse, error)
	MarkContentIncomplete(studentID, contentID uuid.UUID) (*model.MarkCompleteResponse, error)
	GetQuizDetails(teacherID, contentID uuid.UUID) (*model.GetQuizDetailsResponse, error)
	CheckQuizAnswer(param *model.CheckAnswerRequest) (*model.CheckAnswerResponse, error)
	GetContentDetailsForTeacher(contentID, teacherID uuid.UUID) (*model.GetContentDetailsTeacherResponse, error)
}

type ContentService struct {
	db                   *gorm.DB
	contentRepo          repository.IContentRepository
	contentBlockRepo     repository.IContentBlockRepository
	courseRepo           repository.ICourseRepository
	topicRepo            repository.ITopicRepository
	supabase             supabase.Interface
	questionRepo         repository.IQuestionRepository
	optionRepo           repository.IOptionRepository
	contentProgressRepo  repository.IContentProgressRepository
	elearningUserService IELearningUserService
	elearningUserRepo    repository.IELearningUserRepository
	quizConfigRepo       repository.IQuizConfigurationRepository
	notifService         INotificationService
}

func NewContentService(contentRepo repository.IContentRepository, contentBlockRepo repository.IContentBlockRepository, courseRepo repository.ICourseRepository, topicRepo repository.ITopicRepository, supabase supabase.Interface, questionRepo repository.IQuestionRepository, optionRepo repository.IOptionRepository, contentProgressRepo repository.IContentProgressRepository, elearningUserService IELearningUserService, elearningUserRepo repository.IELearningUserRepository, quizConfigRepo repository.IQuizConfigurationRepository, notifService INotificationService) IContentService {
	return &ContentService{
		db:                   mariadb.Connection,
		contentRepo:          contentRepo,
		contentBlockRepo:     contentBlockRepo,
		courseRepo:           courseRepo,
		topicRepo:            topicRepo,
		supabase:             supabase,
		questionRepo:         questionRepo,
		optionRepo:           optionRepo,
		contentProgressRepo:  contentProgressRepo,
		elearningUserService: elearningUserService,
		elearningUserRepo:    elearningUserRepo,
		quizConfigRepo:       quizConfigRepo,
		notifService:         notifService,
	}
}

func (s *ContentService) CreateContent(teacherID, topicID uuid.UUID, param *model.CreateContentRequest) (*model.ContentResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: topicID,
	})
	if err != nil {
		return nil, apperrors.NotFound("topic not found")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.NotFound("course not found")
	}

	if !isTeaching {
		return nil, apperrors.Unauthorized("you're not authorized to create content for this topic")
	}

	sequence, err := s.contentRepo.GetNextSequence(tx, topicID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get next sequence")
	}

	content := &entity.Content{
		ContentID:   uuid.New(),
		TopicID:     topicID,
		Title:       param.Title,
		Type:        param.Type,
		Description: "",
		Sequence:    sequence,
	}

	err = s.contentRepo.CreateContent(tx, content)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create content")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	go func() {
		_ = s.notifService.NotifyNewContent(content.ContentID, topic.CourseID, param.Title, param.Type)
	}()

	return &model.ContentResponse{
		ContentID: content.ContentID,
		Title:     content.Title,
	}, nil
}

func (s *ContentService) AddTextBlock(teacherID, contentID uuid.UUID, param *model.AddTextBlockRequest) (*model.TextBlockResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: contentID,
	})
	if err != nil {
		return nil, apperrors.NotFound("content not found")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.NotFound("topic not found")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.NotFound("course not found")
	}

	if !isTeaching {
		return nil, apperrors.Unauthorized("you're not authorized to add text block for this content")
	}

	sequence, err := s.contentBlockRepo.GetNextSequence(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get next sequence")
	}

	contentBlock := &entity.ContentBlock{
		ContentBlockID: uuid.New(),
		ContentID:      contentID,
		Type:           "text",
		Sequence:       sequence,
		MediaType:      nil,
		MediaURL:       nil,
		TextContent:    param.TextContent,
	}

	err = s.contentBlockRepo.CreateBlockContent(tx, contentBlock)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create content block")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.TextBlockResponse{
		BlockID:     contentBlock.ContentBlockID,
		Type:        contentBlock.Type,
		Sequence:    contentBlock.Sequence,
		TextContent: contentBlock.TextContent,
	}, nil
}

func (s *ContentService) AddMediaBlock(teacherID, contentID uuid.UUID, file *multipart.FileHeader, param *model.AddMediaBlockRequest) (*model.MediaBlockResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: contentID,
	})
	if err != nil {
		return nil, apperrors.NotFound("content not found")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.NotFound("topic not found")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.NotFound("course not found")
	}

	if !isTeaching {
		return nil, apperrors.Unauthorized("you're not authorized to add text block for this content")
	}

	var mediaURL string
	if param.MediaType == "youtube" {
		mediaURL = param.YoutubeURL
	} else {
		mediaURL, _ = s.supabase.UploadFile(file)
	}

	sequence, err := s.contentBlockRepo.GetNextSequence(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get next sequence")
	}

	block := &entity.ContentBlock{
		ContentBlockID: uuid.New(),
		ContentID:      contentID,
		Type:           "media",
		Sequence:       sequence,
		MediaType:      &param.MediaType,
		MediaURL:       &mediaURL,
	}
	err = s.contentBlockRepo.CreateBlockContent(tx, block)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create content block")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.MediaBlockResponse{
		BlockID:   block.ContentBlockID,
		Type:      block.Type,
		Sequence:  block.Sequence,
		MediaType: *block.MediaType,
		MediaURL:  *block.MediaURL,
	}, nil
}

func (s *ContentService) AddQuizBlock(teacherID, contentID uuid.UUID, param *model.AddQuizBlockRequest) (*model.QuizBlockResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: contentID,
	})
	if err != nil {
		return nil, apperrors.NotFound("content not found")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.NotFound("topic not found")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.NotFound("course not found")
	}

	if !isTeaching {
		return nil, apperrors.Unauthorized("you're not authorized to add quiz block for this content")
	}

	if param.QuestionType == "matching" {
		if len(param.MatchingPairs) < 2 {
			return nil, apperrors.BadRequest("matching questions require at least 2 pairs")
		}
	} else {
		if len(param.Options) < 2 {
			return nil, apperrors.BadRequest("questions require at least 2 options")
		}
	}

	sequence, err := s.contentBlockRepo.GetNextSequence(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get next sequence")
	}

	block := &entity.ContentBlock{
		ContentBlockID: uuid.New(),
		ContentID:      contentID,
		Type:           "quiz",
		Sequence:       sequence,
	}

	err = s.contentBlockRepo.CreateBlockContent(tx, block)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create content block")
	}

	points := helper.GetQuestionPoints(param.Difficulty)

	question := &entity.Question{
		QuestionID:   uuid.New(),
		BlockID:      &block.ContentBlockID,
		ContentID:    nil,
		QuestionText: param.Question,
		QuestionType: param.QuestionType,
		Difficulty:   param.Difficulty,
		Points:       points,
		Sequence:     1,
	}

	err = s.questionRepo.CreateQuestion(tx, question)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create question")
	}

	if param.QuestionType == "matching" {
		var matchingPairDetails []model.MatchingPairDetails

		for i, pair := range param.MatchingPairs {
			pairID := uuid.New()
			leftSide := "left"
			rightSide := "right"

			leftOption := &entity.Option{
				OptionID:     uuid.New(),
				QuestionID:   question.QuestionID,
				OptionText:   pair.LeftText,
				IsCorrect:    nil,
				Side:         &leftSide,
				MatchingPair: &pairID,
				Sequence:     i + 1,
			}

			err = s.optionRepo.CreateOption(tx, leftOption)
			if err != nil {
				return nil, apperrors.InternalServer("failed to create left option")
			}

			rightOption := &entity.Option{
				OptionID:     uuid.New(),
				QuestionID:   question.QuestionID,
				OptionText:   pair.RightText,
				IsCorrect:    nil,
				Side:         &rightSide,
				MatchingPair: &pairID,
				Sequence:     i + 1,
			}

			err = s.optionRepo.CreateOption(tx, rightOption)
			if err != nil {
				return nil, apperrors.InternalServer("failed to create right option")
			}

			matchingPairDetails = append(matchingPairDetails, model.MatchingPairDetails{
				PairID:    pairID,
				LeftText:  pair.LeftText,
				RightText: pair.RightText,
			})
		}

		err = tx.Commit().Error
		if err != nil {
			return nil, apperrors.InternalServer("failed to commit transaction")
		}

		return &model.QuizBlockResponse{
			BlockID:  block.ContentBlockID,
			Type:     block.Type,
			Sequence: block.Sequence,
			Question: &model.QuestionDetail{
				QuestionID:    question.QuestionID,
				QuestionText:  question.QuestionText,
				QuestionType:  question.QuestionType,
				Points:        question.Points,
				MatchingPairs: matchingPairDetails,
			},
		}, nil
	}

	var optionDetails []model.OptionDetail
	for i, opt := range param.Options {
		option := &entity.Option{
			OptionID:   uuid.New(),
			QuestionID: question.QuestionID,
			OptionText: opt.Text,
			IsCorrect:  &opt.IsCorrect,

			Sequence: i + 1,
		}

		err = s.optionRepo.CreateOption(tx, option)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create option")
		}

		optionDetails = append(optionDetails, model.OptionDetail{
			OptionID:   option.OptionID,
			OptionText: option.OptionText,
			Sequence:   option.Sequence,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.QuizBlockResponse{
		BlockID:  block.ContentBlockID,
		Type:     block.Type,
		Sequence: block.Sequence,
		Question: &model.QuestionDetail{
			QuestionID:   question.QuestionID,
			QuestionText: question.QuestionText,
			QuestionType: question.QuestionType,
			Points:       question.Points,
			Options:      optionDetails,
		},
	}, nil
}

func (s *ContentService) UpdateContent(teacherID, contentID uuid.UUID, param *model.UpdateContentRequest) (*model.UpdateContentResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{ContentID: contentID})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("content not found")
		}
		return nil, apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: content.TopicID})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	if param.Title == nil {
		return nil, apperrors.BadRequest("title must be provided for update")
	}

	if param.Title != nil {
		content.Title = *param.Title
	}

	err = s.contentRepo.UpdateContent(tx, content)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update content")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.UpdateContentResponse{
		ContentID: content.ContentID,
		Title:     content.Title,
		Sequence:  content.Sequence,
		UpdatedAt: time.Now(),
	}, nil
}

func (s *ContentService) DeleteContent(teacherID, contentID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{ContentID: contentID})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("content not found")
		}
		return apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: content.TopicID})
	if err != nil {
		return apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return apperrors.Forbidden("you are not teaching this course")
	}

	err = s.contentRepo.DeleteContent(tx, contentID)
	if err != nil {
		return apperrors.InternalServer("failed to delete content")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil
}

func (s *ContentService) ReorderBlocks(teacherID, contentID uuid.UUID, param *model.ReorderBlocksRequest) (*model.ReorderBlocksResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{ContentID: contentID})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: content.TopicID})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}
	blocksUpdated := 0
	for _, order := range param.BlockOrders {
		err = s.contentBlockRepo.UpdateBlockSequence(tx, order.BlockID, order.Sequence)
		if err != nil {
			return nil, apperrors.InternalServer("failed to update block sequence")
		}
		blocksUpdated++
	}
	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}
	return &model.ReorderBlocksResponse{
		ContentID:     contentID,
		BlocksUpdated: blocksUpdated,
	}, nil
}

func (s *ContentService) ReorderContents(teacherID, topicID uuid.UUID, param *model.ReorderContentsRequest) (*model.ReorderContentsResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: topicID})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	contentsUpdated := 0
	for _, order := range param.ContentOrders {
		err = s.contentRepo.UpdateContentSequence(tx, order.ContentID, order.Sequence)
		if err != nil {
			return nil, apperrors.InternalServer("failed to update content sequence")
		}
		contentsUpdated++
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.ReorderContentsResponse{
		TopicID:         topicID,
		ContentsUpdated: contentsUpdated,
	}, nil
}

func (s *ContentService) UpdateTextBlock(teacherID, blockID uuid.UUID, param *model.UpdateTextBlockRequest) (*model.UpdateTextBlockResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	block, err := s.contentBlockRepo.GetContentBlock(tx, model.GetContentBlock{
		ContentBlockID: blockID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("block not found")
		}
		return nil, apperrors.InternalServer("failed to get block")
	}

	if block.Type != "text" {
		return nil, apperrors.BadRequest("block type must be text")
	}

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: block.ContentID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	block.TextContent = param.TextContent
	err = s.contentBlockRepo.UpdateBlock(tx, block)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update block")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.UpdateTextBlockResponse{
		BlockID:     block.ContentBlockID,
		Type:        block.Type,
		TextContent: block.TextContent,
		UpdatedAt:   time.Now(),
	}, nil
}

func (s *ContentService) UpdateMediaBlock(teacherID, blockID uuid.UUID, file *multipart.FileHeader, param *model.UpdateMediaBlockRequest) (*model.UpdateMediaBlockResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	block, err := s.contentBlockRepo.GetContentBlock(tx, model.GetContentBlock{
		ContentBlockID: blockID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("block not found")
		}
		return nil, apperrors.InternalServer("failed to get block")
	}

	if block.Type != "media" {
		return nil, apperrors.BadRequest("block is not a media block")
	}

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: block.ContentID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	var mediaURL string
	if param.MediaType == "video" {
		mediaURL = param.YoutubeURL
	} else {
		mediaURL, err = s.supabase.UploadFile(file)
		if err != nil {
			return nil, apperrors.InternalServer("failed to upload file")
		}
	}

	block.MediaType = &param.MediaType
	block.MediaURL = &mediaURL

	err = s.contentBlockRepo.UpdateBlock(tx, block)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update block")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.UpdateMediaBlockResponse{
		BlockID:   block.ContentBlockID,
		Type:      block.Type,
		MediaType: *block.MediaType,
		MediaURL:  *block.MediaURL,
		UpdatedAt: time.Now(),
	}, nil

}

func (s *ContentService) UpdateQuizBlock(teacherID, blockID uuid.UUID, param *model.UpdateQuizBlockRequest) (*model.UpdateQuizBlockResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	block, err := s.contentBlockRepo.GetContentBlock(tx, model.GetContentBlock{
		ContentBlockID: blockID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("block not found")
		}
		return nil, apperrors.InternalServer("failed to get block")
	}

	if block.Type != "quiz" {
		return nil, apperrors.BadRequest("block is not a quiz block")
	}

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: block.ContentID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	if len(block.Questions) == 0 {
		return nil, apperrors.BadRequest("block has no questions")
	}

	question := &block.Questions[0]
	question.QuestionText = param.Question
	question.QuestionType = param.QuestionType
	question.Points = param.Points

	err = s.questionRepo.UpdateQuestion(tx, question)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update question")
	}

	err = s.optionRepo.DeleteOptionsByQuestionID(tx, question.QuestionID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to delete old options")
	}

	for i, opt := range param.Options {
		option := &entity.Option{
			OptionID:   uuid.New(),
			QuestionID: question.QuestionID,
			OptionText: opt.Text,
			IsCorrect:  &opt.IsCorrect,
			Sequence:   i + 1,
		}

		err = s.optionRepo.CreateOption(tx, option)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create option")
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.UpdateQuizBlockResponse{
		BlockID:    block.ContentBlockID,
		Type:       block.Type,
		QuestionID: question.QuestionID,
		UpdatedAt:  time.Now(),
	}, nil

}

func (s *ContentService) DeleteBlock(teacherID, blockID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	block, err := s.contentBlockRepo.GetContentBlock(tx, model.GetContentBlock{
		ContentBlockID: blockID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("block not found")
		}
		return apperrors.InternalServer("failed to get block")
	}

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{ContentID: block.ContentID})
	if err != nil {
		return apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: content.TopicID})
	if err != nil {
		return apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return apperrors.Forbidden("you are not teaching this course")
	}

	err = s.contentBlockRepo.DeleteBlock(tx, blockID)
	if err != nil {
		return apperrors.InternalServer("failed to delete block")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	return nil

}

func (s *ContentService) GetContentDetails(studentID, contentID uuid.UUID) (*model.GetContentDetailsResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: contentID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("content not found")
		}
		return nil, apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, topic.CourseID, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check enrollment status")
	}
	if !isEnrolled {
		return nil, apperrors.Forbidden("you are not enrolled in this course")
	}

	blocks, err := s.contentBlockRepo.GetBlocksWithDetails(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get blocks")
	}

	isCompleted, err := s.contentProgressRepo.IsContentCompleted(tx, studentID, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check completion status")
	}

	var blockDetails []model.BlockDetail
	for _, block := range blocks {
		blockDetail := model.BlockDetail{
			BlockID:  block.ContentBlockID,
			Type:     block.Type,
			Sequence: block.Sequence,
		}

		switch block.Type {
		case "text":
			blockDetail.TextContent = block.TextContent

		case "media":
			blockDetail.MediaType = *block.MediaType
			blockDetail.MediaURL = *block.MediaURL

		case "quiz":
			var questions []model.QuestionDetail
			for _, question := range block.Questions {
				var options []model.OptionDetail
				for _, opt := range question.Options {
					options = append(options, model.OptionDetail{
						OptionID:   opt.OptionID,
						OptionText: opt.OptionText,
						Sequence:   opt.Sequence,
					})
				}

				questions = append(questions, model.QuestionDetail{
					QuestionID:   question.QuestionID,
					QuestionText: question.QuestionText,
					QuestionType: question.QuestionType,
					Points:       question.Points,
					Options:      options,
				})
			}
			blockDetail.Questions = questions
		}
		blockDetails = append(blockDetails, blockDetail)
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.GetContentDetailsResponse{
		ContentID:   content.ContentID,
		Title:       content.Title,
		Type:        content.Type,
		Sequence:    content.Sequence,
		TopicID:     topic.TopicID,
		TopicName:   topic.Name,
		IsCompleted: isCompleted,
		Blocks:      blockDetails,
	}, nil

}

func (s *ContentService) AddQuestionToQuizBlock(teacherID, blockID uuid.UUID, param *model.AddQuestionRequest) (*model.AddQuestionResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	block, err := s.contentBlockRepo.GetContentBlock(tx, model.GetContentBlock{
		ContentBlockID: blockID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("block not found")
		}
		return nil, apperrors.InternalServer("failed to get block")
	}

	if block.Type != "quiz" {
		return nil, apperrors.BadRequest("block is not a quiz block")
	}

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: block.ContentID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	if param.QuestionType == "matching" {
		if len(param.MatchingPairs) < 2 {
			return nil, apperrors.BadRequest("matching questions require at least 2 pairs")
		}
	} else {
		if len(param.Options) < 2 {
			return nil, apperrors.BadRequest("questions require at least 2 options")
		}
	}

	points := helper.GetQuestionPoints(param.Difficulty)

	question := &entity.Question{
		QuestionID:   uuid.New(),
		BlockID:      &blockID,
		QuestionText: param.QuestionText,
		QuestionType: param.QuestionType,
		Difficulty:   param.Difficulty,
		Points:       points,
	}

	err = s.questionRepo.CreateQuestion(tx, question)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create question")
	}

	if param.QuestionType == "matching" {
		var matchingPairDetails []model.MatchingPairDetails

		for i, pair := range param.MatchingPairs {
			pairID := uuid.New()
			leftSide := "left"
			rightSide := "right"

			leftOption := &entity.Option{
				OptionID:     uuid.New(),
				QuestionID:   question.QuestionID,
				OptionText:   pair.LeftText,
				IsCorrect:    nil,
				Side:         &leftSide,
				MatchingPair: &pairID,
				Sequence:     i + 1,
			}

			err = s.optionRepo.CreateOption(tx, leftOption)
			if err != nil {
				return nil, apperrors.InternalServer("failed to create left option")
			}

			rightOption := &entity.Option{
				OptionID:     uuid.New(),
				QuestionID:   question.QuestionID,
				OptionText:   pair.RightText,
				IsCorrect:    nil,
				Side:         &rightSide,
				MatchingPair: &pairID,
				Sequence:     i + 1,
			}

			err = s.optionRepo.CreateOption(tx, rightOption)
			if err != nil {
				return nil, apperrors.InternalServer("failed to create right option")
			}

			matchingPairDetails = append(matchingPairDetails, model.MatchingPairDetails{
				PairID:    pairID,
				LeftText:  pair.LeftText,
				RightText: pair.RightText,
			})
		}

		err = tx.Commit().Error
		if err != nil {
			return nil, apperrors.InternalServer("failed to commit transaction")
		}

		return &model.AddQuestionResponse{
			QuestionID:    question.QuestionID,
			QuestionText:  question.QuestionText,
			QuestionType:  question.QuestionType,
			Difficulty:    question.Difficulty,
			Points:        question.Points,
			MatchingPairs: matchingPairDetails,
		}, nil
	}

	var optionDetail []model.OptionDetail
	for i, opt := range param.Options {
		option := &entity.Option{
			OptionID:   uuid.New(),
			QuestionID: question.QuestionID,
			OptionText: opt.Text,
			IsCorrect:  &opt.IsCorrect,
			Sequence:   i + 1,
		}

		err = s.optionRepo.CreateOption(tx, option)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create option")
		}

		optionDetail = append(optionDetail, model.OptionDetail{
			OptionID:   option.OptionID,
			OptionText: option.OptionText,
			Sequence:   option.Sequence,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.AddQuestionResponse{
		QuestionID:   question.QuestionID,
		QuestionText: question.QuestionText,
		QuestionType: question.QuestionType,
		Points:       question.Points,
		Options:      optionDetail,
	}, nil
}

func (s *ContentService) MarkContentComplete(studentID, contentID uuid.UUID) (*model.MarkCompleteResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: contentID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("content not found")
		}
		return nil, apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, topic.CourseID, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check enrollment status")
	}
	if !isEnrolled {
		return nil, apperrors.Forbidden("you are not enrolled in this course")
	}

	existingProgress, err := s.contentProgressRepo.GetContentProgress(tx, studentID, contentID)
	alreadyCompleted := false

	if err == nil && existingProgress != nil {
		if existingProgress.IsCompleted {
			return nil, apperrors.BadRequest("content already completed")
		}
		alreadyCompleted = false
	} else {
		alreadyCompleted = false
	}

	err = s.contentProgressRepo.MarkContentComplete(tx, studentID, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to mark content complete")
	}

	expGained := 0
	if !alreadyCompleted {
		awarded, err := s.elearningUserService.AwardExp(tx, studentID, contentID, 100, "content_complete")
		if err != nil {
			log.Printf("failed to award exp: %v", err)
		}
		if awarded {
			expGained = 100
		}
	}

	user, err := s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: studentID,
	})
	totalExp := 0
	if err == nil {
		totalExp = user.TotalExp
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	now := time.Now()
	return &model.MarkCompleteResponse{
		ContentID:   contentID,
		IsCompleted: true,
		CompletedAt: &now,
		ExpGained:   expGained,
		TotalExp:    totalExp,
	}, nil
}

func (s *ContentService) MarkContentIncomplete(studentID, contentID uuid.UUID) (*model.MarkCompleteResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: contentID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("content not found")
		}
		return nil, apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, topic.CourseID, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check enrollment status")
	}
	if !isEnrolled {
		return nil, apperrors.Forbidden("you are not enrolled in this course")
	}

	err = s.contentProgressRepo.MarkContentIncomplete(tx, studentID, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to mark content incomplete")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	now := time.Now()
	return &model.MarkCompleteResponse{
		ContentID:   contentID,
		IsCompleted: false,
		CompletedAt: &now,
	}, nil
}

func (s *ContentService) GetQuizDetails(teacherID, contentID uuid.UUID) (*model.GetQuizDetailsResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: contentID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("content not found")
		}
		return nil, apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check teaching status")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	config, err := s.contentRepo.GetQuizConfig(tx, contentID)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, apperrors.InternalServer("failed to get quiz config")
	}

	questions, err := s.questionRepo.GetQuestionByContentID(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get questions")
	}

	var quizQuestions []model.QuizQuestion
	for _, q := range questions {
		quizQuestion := model.QuizQuestion{
			QuestionID: q.QuestionID,
			Text:       q.QuestionText,
			Type:       q.QuestionType,
			Points:     q.Points,
			Difficulty: q.Difficulty,
		}

		if q.QuestionType == "matching" {
			var leftOptions []model.MatchingOption
			var rightOptions []model.MatchingOption

			for _, o := range q.Options {
				if o.Side != nil {
					switch *o.Side {
					case "left":
						leftOptions = append(leftOptions, model.MatchingOption{
							OptionID:   o.OptionID,
							OptionText: o.OptionText,
						})
					case "right":
						rightOptions = append(rightOptions, model.MatchingOption{
							OptionID:   o.OptionID,
							OptionText: o.OptionText,
						})
					}
				}
			}

			quizQuestion.LeftOptions = leftOptions
			quizQuestion.RightOptions = rightOptions
		} else {
			var options []model.QuizOption
			for _, o := range q.Options {
				isCorrect := false
				if o.IsCorrect != nil {
					isCorrect = *o.IsCorrect
				}
				options = append(options, model.QuizOption{
					OptionID:  o.OptionID,
					Text:      o.OptionText,
					IsCorrect: isCorrect,
				})
			}
			quizQuestion.Options = options
		}

		quizQuestions = append(quizQuestions, quizQuestion)
	}

	settings := model.QuizSettings{}
	if config != nil {
		if config.TimeLimitMinutes != nil {
			settings.TimeLimit = *config.TimeLimitMinutes
		}
		settings.PassingScore = int(config.PassingScore)
		settings.QuestionsToShow = config.QuestionsToShow
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.GetQuizDetailsResponse{
		ContentID:   content.ContentID,
		Title:       content.Title,
		Description: content.Description,
		Settings:    settings,
		Questions:   quizQuestions,
	}, nil
}

func (s *ContentService) CheckQuizAnswer(param *model.CheckAnswerRequest) (*model.CheckAnswerResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	question, err := s.questionRepo.GetQuestion(tx, model.QuestionParam{
		QuestionID: param.QuestionID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("question not found")
		}
		return nil, apperrors.InternalServer("failed to get question")
	}

	options, err := s.optionRepo.GetOptionsByQuestionID(tx, question.QuestionID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get options")
	}

	var correctOptionID *uuid.UUID
	var correctOptionIDs []uuid.UUID
	var correctPairs []model.MatchingPairRequest
	var isCorrect bool

	if question.QuestionType == "matching" {
		correctPairsMap := make(map[uuid.UUID]uuid.UUID)
		for _, opt := range options {
			if opt.Side != nil && *opt.Side == "left" && opt.MatchingPair != nil {
				for _, rightOpt := range options {
					if rightOpt.MatchingPair != nil && *rightOpt.MatchingPair == *opt.MatchingPair {
						if rightOpt.Side != nil && *rightOpt.Side == "right" {
							correctPairsMap[opt.OptionID] = rightOpt.OptionID
							correctPairs = append(correctPairs, model.MatchingPairRequest{
								LeftText:  opt.OptionText,
								RightText: rightOpt.OptionText,
							})
							break
						}
					}
				}
			}
		}

		if len(param.MatchingPairs) == len(correctPairsMap) {
			allCorrect := true
			for _, pair := range param.MatchingPairs {
				correctRightID, exists := correctPairsMap[pair.LeftOptionID]
				if !exists || correctRightID != pair.RightOptionID {
					allCorrect = false
					break
				}
			}
			isCorrect = allCorrect
		}
	} else {
		correctOptionsMap := make(map[uuid.UUID]bool)
		for _, opt := range options {
			if opt.IsCorrect != nil && *opt.IsCorrect {
				correctOptionIDs = append(correctOptionIDs, opt.OptionID)
				correctOptionsMap[opt.OptionID] = true

				id := opt.OptionID
				correctOptionID = &id
			}
		}

		if len(param.SelectedOptionIDs) > 0 {
			if len(param.SelectedOptionIDs) == len(correctOptionsMap) {
				matchCount := 0
				for _, selectedID := range param.SelectedOptionIDs {
					if correctOptionsMap[selectedID] {
						matchCount++
					}
				}
				if matchCount == len(correctOptionsMap) {
					isCorrect = true
				}
			}
		} else if param.SelectedOptionID != nil {
			if correctOptionsMap[*param.SelectedOptionID] {
				isCorrect = true
			}
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	response := &model.CheckAnswerResponse{
		QuestionID: param.QuestionID,
		IsCorrect:  isCorrect,
	}

	if !isCorrect {
		response.CorrectOptionID = correctOptionID
		response.CorrectOptionIDs = correctOptionIDs
		response.CorrectPairs = correctPairs
	}

	return response, nil
}

func (s *ContentService) GetContentDetailsForTeacher(contentID, teacherID uuid.UUID) (*model.GetContentDetailsTeacherResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: contentID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("content not found")
		}
		return nil, apperrors.InternalServer("failed to get content")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check teaching status")
	}
	if !isTeaching {
		return nil, apperrors.Forbidden("you are not teaching this course")
	}

	blocks, err := s.contentBlockRepo.GetBlocksWithDetails(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get blocks")
	}

	var blockResponse []model.ContentBlockTeacher
	var quizConfig *model.QuizConfigurationDetail

	for _, block := range blocks {
		blockResp := model.ContentBlockTeacher{
			BlockID:     block.ContentBlockID,
			Type:        block.Type,
			Order:       block.Sequence,
			TextContent: &block.TextContent,
			MediaURL:    block.MediaURL,
			MediaType:   block.MediaType,
		}

		if block.Type == "quiz" {
			var questionResponses []model.QuestionDetailTeacher
			for _, q := range block.Questions {
				if q.QuestionType == "matching" {
					var matchingPairs []model.MatchingPairDetails
					pairMap := make(map[uuid.UUID]*model.MatchingPairDetails)

					for _, opt := range q.Options {
						if opt.MatchingPair != nil {
							pairID := *opt.MatchingPair
							if _, exists := pairMap[pairID]; !exists {
								pairMap[pairID] = &model.MatchingPairDetails{
									PairID: pairID,
								}
							}

							if opt.Side != nil && *opt.Side == "left" {
								pairMap[pairID].LeftText = opt.OptionText
								pairMap[pairID].LeftOptionID = opt.OptionID
							} else if opt.Side != nil && *opt.Side == "right" {
								pairMap[pairID].RightText = opt.OptionText
								pairMap[pairID].RightOptionID = opt.OptionID
							}
						}
					}

					for _, pair := range pairMap {
						matchingPairs = append(matchingPairs, *pair)
					}

					questionResponses = append(questionResponses, model.QuestionDetailTeacher{
						QuestionID:    q.QuestionID,
						QuestionText:  q.QuestionText,
						QuestionType:  q.QuestionType,
						Points:        q.Points,
						Explanation:   q.Explanation,
						MatchingPairs: matchingPairs,
					})
				} else {
					var optionResponses []model.OptionDetailTeacher
					for _, opt := range q.Options {
						optionResponses = append(optionResponses, model.OptionDetailTeacher{
							OptionID:   opt.OptionID,
							OptionText: opt.OptionText,
							IsCorrect:  opt.IsCorrect != nil && *opt.IsCorrect,
						})
					}
					questionResponses = append(questionResponses, model.QuestionDetailTeacher{
						QuestionID:   q.QuestionID,
						QuestionText: q.QuestionText,
						QuestionType: q.QuestionType,
						Points:       q.Points,
						Explanation:  q.Explanation,
						Options:      optionResponses,
					})
				}
			}
			blockResp.Questions = questionResponses
		}
		blockResponse = append(blockResponse, blockResp)
	}

	if content.Type == "quiz" {
		config, err := s.quizConfigRepo.GetConfig(tx, model.ConfigParam{
			ContentID: contentID,
		})
		if err == nil {
			quizConfig = &model.QuizConfigurationDetail{
				PassingScore: config.PassingScore,
				TimeLimit:    config.TimeLimitMinutes,
			}
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.GetContentDetailsTeacherResponse{
		ContentID:   content.ContentID,
		Title:       content.Title,
		Description: content.Description,
		Type:        content.Type,
		Blocks:      blockResponse,
		QuizConfig:  quizConfig,
	}, nil

}
