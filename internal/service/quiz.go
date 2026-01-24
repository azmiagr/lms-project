package service

import (
	"stuudi/entity"
	"stuudi/internal/repository"
	"stuudi/model"
	"stuudi/pkg/database/mariadb"
	apperrors "stuudi/pkg/errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IQuizService interface {
	ConfigureQuiz(teacherID, contentID uuid.UUID, param *model.ConfigureQuizRequest) (*model.QuizConfigurationResponse, error)
	GetQuizConfiguration(teacherID, contentID uuid.UUID) (*model.QuizConfigurationResponse, error)
	AddQuestionToQuiz(teacherID, contentID uuid.UUID, param *model.AddQuestionToQuizRequest) (*model.AddQuestionToQuizResponse, error)
}

type QuizService struct {
	db             *gorm.DB
	quizConfigRepo repository.IQuizConfigurationRepository
	contentRepo    repository.IContentRepository
	topicRepo      repository.ITopicRepository
	courseRepo     repository.ICourseRepository
	questionRepo   repository.IQuestionRepository
	optionRepo     repository.IOptionRepository
}

func NewQuizService(quizConfigRepo repository.IQuizConfigurationRepository, contentRepo repository.IContentRepository, topicRepo repository.ITopicRepository, courseRepo repository.ICourseRepository, questionRepo repository.IQuestionRepository, optionRepo repository.IOptionRepository) IQuizService {
	return &QuizService{
		db:             mariadb.Connection,
		quizConfigRepo: quizConfigRepo,
		contentRepo:    contentRepo,
		topicRepo:      topicRepo,
		courseRepo:     courseRepo,
		questionRepo:   questionRepo,
		optionRepo:     optionRepo,
	}
}

func (s *QuizService) ConfigureQuiz(teacherID, contentID uuid.UUID, param *model.ConfigureQuizRequest) (*model.QuizConfigurationResponse, error) {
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

	if content.Type != "quiz" {
		return nil, apperrors.BadRequest("content type is not quiz")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get topic")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("user is not teaching this course")
	}

	totalQuestion, err := s.quizConfigRepo.CountQuestionsByContentID(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to count questions")
	}

	if param.QuestionsToShow > totalQuestion {
		return nil, apperrors.BadRequest("questions to show is greater than total questions")
	}

	config := &entity.QuizConfiguration{
		QuizConfigurationID:  uuid.New(),
		ContentID:            contentID,
		TotalQuestionsInBank: totalQuestion,
		QuestionsToShow:      param.QuestionsToShow,
		IsRandomOrder:        param.IsRandomOrder,
		IsRandomSelection:    param.IsRandomSelection,
		PassingScore:         param.PassingScore,
		TimeLimitMinutes:     param.TimeLimitMinutes,
	}

	err = s.quizConfigRepo.CreateOrUpdateConfig(tx, config)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create or update config")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.QuizConfigurationResponse{
		ConfigID:             config.QuizConfigurationID,
		ContentID:            config.ContentID,
		TotalQuestionsInBank: totalQuestion,
		QuestionsToShow:      config.QuestionsToShow,
		IsRandomOrder:        config.IsRandomOrder,
		IsRandomSelection:    config.IsRandomSelection,
		PassingScore:         config.PassingScore,
		TimeLimitMinutes:     config.TimeLimitMinutes,
		CreatedAt:            config.CreatedAt,
		UpdatedAt:            config.UpdatedAt,
	}, nil
}

func (s *QuizService) GetQuizConfiguration(teacherID, contentID uuid.UUID) (*model.QuizConfigurationResponse, error) {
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
		return nil, apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("user is not teaching this course")
	}

	config, err := s.quizConfigRepo.GetConfig(tx, model.ConfigParam{
		ContentID: contentID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("quiz configuration not found")
		}
		return nil, apperrors.InternalServer("failed to get quiz configuration")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.QuizConfigurationResponse{
		ConfigID:             config.QuizConfigurationID,
		ContentID:            config.ContentID,
		TotalQuestionsInBank: config.TotalQuestionsInBank,
		QuestionsToShow:      config.QuestionsToShow,
		IsRandomOrder:        config.IsRandomOrder,
		IsRandomSelection:    config.IsRandomSelection,
		PassingScore:         config.PassingScore,
		TimeLimitMinutes:     config.TimeLimitMinutes,
		CreatedAt:            config.CreatedAt,
		UpdatedAt:            config.UpdatedAt,
	}, nil
}

func (s *QuizService) AddQuestionToQuiz(teacherID, contentID uuid.UUID, param *model.AddQuestionToQuizRequest) (*model.AddQuestionToQuizResponse, error) {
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

	if content.Type != "quiz" {
		return nil, apperrors.BadRequest("content type is not quiz")
	}

	topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
		TopicID: content.TopicID,
	})
	if err != nil {
		return nil, apperrors.BadRequest("topic not found")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, topic.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("user is not teaching this course")
	}

	sequence, err := s.questionRepo.GetNextSequence(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get next sequence")
	}

	points := getPointsFromDifficulty(param.Difficulty)

	question := &entity.Question{
		QuestionID:   uuid.New(),
		ContentID:    &contentID,
		BlockID:      nil,
		QuestionText: param.QuestionText,
		QuestionType: param.QuestionType,
		Difficulty:   param.Difficulty,
		Points:       points,
		Explanation:  param.Explanation,
		ImageURL:     param.ImageURL,
		Sequence:     sequence,
	}

	err = s.questionRepo.CreateQuestion(tx, question)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create question")
	}

	if param.QuestionType == "matching" {
		return s.createMatchingQuestion(tx, question, param)
	} else {
		return s.createRegulerQuestion(tx, question, param)
	}

}

func (s *QuizService) createRegulerQuestion(tx *gorm.DB, question *entity.Question, param *model.AddQuestionToQuizRequest) (*model.AddQuestionToQuizResponse, error) {
	var optionDetails []model.OptionDetail

	for i, opt := range param.Options {
		option := &entity.Option{
			OptionID:     uuid.New(),
			QuestionID:   question.QuestionID,
			OptionText:   opt.Text,
			IsCorrect:    &opt.IsCorrect,
			Side:         nil,
			MatchingPair: nil,
			Sequence:     i + 1,
		}

		err := s.optionRepo.CreateOption(tx, option)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create option")
		}

		optionDetails = append(optionDetails, model.OptionDetail{
			OptionID:   option.OptionID,
			OptionText: option.OptionText,
			Sequence:   option.Sequence,
		})
	}

	err := tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.AddQuestionToQuizResponse{
		QuestionID:   question.QuestionID,
		QuestionText: question.QuestionText,
		QuestionType: question.QuestionType,
		Difficulty:   question.Difficulty,
		Points:       question.Points,
		Explanation:  question.Explanation,
		Sequence:     question.Sequence,
		Options:      optionDetails,
	}, nil
}

func (s *QuizService) createMatchingQuestion(tx *gorm.DB, question *entity.Question, param *model.AddQuestionToQuizRequest) (*model.AddQuestionToQuizResponse, error) {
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

		err := s.optionRepo.CreateOption(tx, leftOption)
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

	err := tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.AddQuestionToQuizResponse{
		QuestionID:    question.QuestionID,
		QuestionText:  question.QuestionText,
		QuestionType:  question.QuestionType,
		Difficulty:    question.Difficulty,
		Points:        question.Points,
		Explanation:   question.Explanation,
		Sequence:      question.Sequence,
		MatchingPairs: matchingPairDetails,
	}, nil
}
