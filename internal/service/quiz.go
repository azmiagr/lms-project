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
	UpdateQuestion(teacherID, questionID uuid.UUID, param *model.UpdateQuestionRequest) (*model.AddQuestionToQuizResponse, error)
	DeleteQuestion(teacherID, questionID uuid.UUID) error
	GetQuizResults(teacherID, contentID uuid.UUID) (*model.QuizResultResponse, error)
}

type QuizService struct {
	db                *gorm.DB
	quizConfigRepo    repository.IQuizConfigurationRepository
	contentRepo       repository.IContentRepository
	topicRepo         repository.ITopicRepository
	courseRepo        repository.ICourseRepository
	questionRepo      repository.IQuestionRepository
	optionRepo        repository.IOptionRepository
	contentBlockRepo  repository.IContentBlockRepository
	quizAttemptsRepo  repository.IQuizAttemptsRepository
	elearningUserRepo repository.IELearningUserRepository
}

func NewQuizService(quizConfigRepo repository.IQuizConfigurationRepository, contentRepo repository.IContentRepository, topicRepo repository.ITopicRepository, courseRepo repository.ICourseRepository, questionRepo repository.IQuestionRepository, optionRepo repository.IOptionRepository, contentBlockRepo repository.IContentBlockRepository, quizAttemptsRepo repository.IQuizAttemptsRepository, elearningUserRepo repository.IELearningUserRepository) IQuizService {
	return &QuizService{
		db:                mariadb.Connection,
		quizConfigRepo:    quizConfigRepo,
		contentRepo:       contentRepo,
		topicRepo:         topicRepo,
		courseRepo:        courseRepo,
		questionRepo:      questionRepo,
		optionRepo:        optionRepo,
		contentBlockRepo:  contentBlockRepo,
		quizAttemptsRepo:  quizAttemptsRepo,
		elearningUserRepo: elearningUserRepo,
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

func (s *QuizService) UpdateQuestion(teacherID, questionID uuid.UUID, param *model.UpdateQuestionRequest) (*model.AddQuestionToQuizResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	question, err := s.questionRepo.GetQuestion(tx, model.QuestionParam{
		QuestionID: questionID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("question not found")
		}
		return nil, apperrors.InternalServer("failed to get question")
	}

	var contentID uuid.UUID
	if question.ContentID != nil {
		contentID = *question.ContentID
	} else if question.BlockID != nil {
		block, err := s.contentBlockRepo.GetContentBlock(tx, model.GetContentBlock{
			ContentBlockID: *question.BlockID,
		})
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, apperrors.NotFound("block not found")
			}
			return nil, apperrors.InternalServer("failed to get block")
		}
		contentID = block.ContentID
	}

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: contentID,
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

	if param.QuestionText != nil {
		question.QuestionText = *param.QuestionText
	}
	if param.QuestionType != nil {
		question.QuestionType = *param.QuestionType
	}
	if param.Difficulty != nil {
		question.Difficulty = *param.Difficulty
		question.Points = getPointsFromDifficulty(*param.Difficulty)
	}
	if param.Explanation != nil {
		question.Explanation = param.Explanation
	}
	if param.ImageURL != nil {
		question.ImageURL = param.ImageURL
	}

	err = s.questionRepo.UpdateQuestion(tx, question)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update question")
	}

	if len(param.Options) > 0 || len(param.MatchingPairs) > 0 {
		err = s.optionRepo.DeleteOptionsByQuestionID(tx, questionID)
		if err != nil {
			return nil, apperrors.InternalServer("failed to delete old options")
		}

		addParam := &model.AddQuestionToQuizRequest{
			QuestionText:  question.QuestionText,
			QuestionType:  question.QuestionType,
			Difficulty:    question.Difficulty,
			Explanation:   question.Explanation,
			ImageURL:      question.ImageURL,
			Options:       param.Options,
			MatchingPairs: param.MatchingPairs,
		}

		if param.QuestionType != nil && *param.QuestionType == "matching" {
			return s.createMatchingQuestion(tx, question, addParam)
		} else {
			return s.createRegulerQuestion(tx, question, addParam)
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	updatedQuestion, err := s.questionRepo.GetQuestion(tx, model.QuestionParam{
		QuestionID: questionID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get updated question")
	}

	return buildQuestionResponse(updatedQuestion), nil
}

func (s *QuizService) DeleteQuestion(teacherID, questionID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	question, err := s.questionRepo.GetQuestion(tx, model.QuestionParam{
		QuestionID: questionID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("question not found")
		}
		return apperrors.InternalServer("failed to get question")
	}

	var contentID uuid.UUID
	if question.ContentID != nil {
		contentID = *question.ContentID
	} else if question.BlockID != nil {
		block, err := s.contentBlockRepo.GetContentBlock(tx, model.GetContentBlock{
			ContentBlockID: *question.BlockID,
		})
		if err != nil {
			return apperrors.InternalServer("failed to get block")
		}
		contentID = block.ContentID
	}
	content, err := s.contentRepo.GetContent(tx, model.ContentParam{ContentID: contentID})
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

	err = s.questionRepo.DeleteQuestion(tx, questionID)
	if err != nil {
		return apperrors.InternalServer("failed to delete question")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}
	return nil
}

func (s *QuizService) GetQuizResults(teacherID, contentID uuid.UUID) (*model.QuizResultResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{ContentID: contentID})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("content not found")
		}
		return nil, apperrors.InternalServer("failed to get content")
	}

	if content.Type != "quiz" {
		return nil, apperrors.BadRequest("content is not a quiz")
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

	config, err := s.quizConfigRepo.GetConfig(tx, model.ConfigParam{
		ContentID: contentID,
	})
	if err != nil {
		config = &entity.QuizConfiguration{
			PassingScore: 60.0,
		}
	}

	attempts, err := s.quizAttemptsRepo.GetAttemptsByContentID(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get attempts")
	}
	totalAttempts := len(attempts)
	var totalScore int
	var passedCount int
	var attemptDetails []model.StudentAttemptDetail
	for _, attempt := range attempts {

		student, err := s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
			ElearningUserID: attempt.ElearningUserID,
		})
		if err != nil {
			continue
		}
		totalScore += attempt.Score
		percentage := float64(attempt.Score) / float64(attempt.TotalQuestion) * 100

		if percentage >= config.PassingScore {
			passedCount++
		}

		attemptDetails = append(attemptDetails, model.StudentAttemptDetail{
			AttemptID:      attempt.AttemptID,
			StudentID:      attempt.ElearningUserID,
			StudentName:    student.FirstName + " " + student.LastName,
			StudentEmail:   student.Email,
			Score:          attempt.Score,
			TotalQuestions: attempt.TotalQuestion,
			CorrectAnswers: attempt.CorrectAnswer,
			Percentage:     percentage,
			StartedAt:      attempt.StartedAt,
			FinishedAt:     attempt.FinishedAt,
		})
	}

	var averageScore float64
	var passRate float64
	if totalAttempts > 0 {
		averageScore = float64(totalScore) / float64(totalAttempts)
		passRate = float64(passedCount) / float64(totalAttempts) * 100
	}
	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}
	return &model.QuizResultResponse{
		ContentID:     contentID,
		ContentTitle:  content.Title,
		TotalAttempts: totalAttempts,
		AverageScore:  averageScore,
		PassRate:      passRate,
		Attempts:      attemptDetails,
	}, nil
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

func buildQuestionResponse(question *entity.Question) *model.AddQuestionToQuizResponse {
	response := &model.AddQuestionToQuizResponse{
		QuestionID:   question.QuestionID,
		QuestionText: question.QuestionText,
		QuestionType: question.QuestionType,
		Difficulty:   question.Difficulty,
		Points:       question.Points,
		Explanation:  question.Explanation,
		ImageURL:     question.ImageURL,
		Sequence:     question.Sequence,
	}

	if question.QuestionType == "matching" {
		pairMap := make(map[uuid.UUID]*model.MatchingPairDetails)

		for _, opt := range question.Options {
			if opt.MatchingPair != nil && opt.Side != nil {
				pairID := *opt.MatchingPair

				if pair, exists := pairMap[pairID]; exists {
					if *opt.Side == "right" {
						pair.RightText = opt.OptionText
					}
				} else {
					pair := &model.MatchingPairDetails{
						PairID: pairID,
					}
					if *opt.Side == "left" {
						pair.LeftText = opt.OptionText
					} else {
						pair.RightText = opt.OptionText
					}
					pairMap[pairID] = pair
				}
			}
		}

		for _, pair := range pairMap {
			response.MatchingPairs = append(response.MatchingPairs, *pair)
		}
	} else {
		for _, opt := range question.Options {
			response.Options = append(response.Options, model.OptionDetail{
				OptionID:   opt.OptionID,
				OptionText: opt.OptionText,
				Sequence:   opt.Sequence,
			})
		}
	}

	return response
}
