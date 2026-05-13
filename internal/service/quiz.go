package service

import (
	"encoding/json"
	"fmt"
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	apperrors "github.com/azmiagr/lms-project/pkg/errors"
	"github.com/azmiagr/lms-project/pkg/helper"
	"github.com/azmiagr/lms-project/pkg/supabase"
	"log"
	"math/rand"
	"mime/multipart"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IQuizService interface {
	ConfigureQuiz(teacherID, contentID uuid.UUID, param *model.ConfigureQuizRequest) (*model.QuizConfigurationResponse, error)
	GetQuizConfiguration(teacherID, contentID uuid.UUID) (*model.QuizConfigurationResponse, error)
	AddQuestionToQuiz(teacherID, contentID uuid.UUID, file *multipart.FileHeader, param *model.AddQuestionToQuizRequest) (*model.AddQuestionToQuizResponse, error)
	UpdateQuestion(teacherID, questionID uuid.UUID, file *multipart.FileHeader, removeImage bool, param *model.UpdateQuestionRequest) (*model.AddQuestionToQuizResponse, error)
	DeleteQuestion(teacherID, questionID uuid.UUID) error
	GetQuizResults(teacherID, contentID uuid.UUID) (*model.QuizResultResponse, error)
	StartQuiz(studentID, contentID uuid.UUID) (*model.StartQuizResponse, error)
	SubmitAnswer(studentID, attemptID uuid.UUID, param *model.SubmitAnswerRequest) (*model.SubmitAnswerResponse, error)
	SubmitQuiz(studentID, attemptID uuid.UUID) (*model.SubmitQuizResponse, error)
	ViewQuizResult(studentID, attemptID uuid.UUID) (*model.ViewQuizResultResponse, error)
	ResumeQuiz(studentID, contentID uuid.UUID) (*model.ResumeQuizResponse, error)
	GetMyQuizAttempts(studentID uuid.UUID) ([]*model.GetMyQuizAttemptsResponse, error)
	ClearAnswer(studentID, attemptID uuid.UUID, questionID uuid.UUID) (*model.ClearAnswerResponse, error)
}

type QuizService struct {
	db                   *gorm.DB
	quizConfigRepo       repository.IQuizConfigurationRepository
	contentRepo          repository.IContentRepository
	topicRepo            repository.ITopicRepository
	courseRepo           repository.ICourseRepository
	questionRepo         repository.IQuestionRepository
	optionRepo           repository.IOptionRepository
	contentBlockRepo     repository.IContentBlockRepository
	quizAttemptsRepo     repository.IQuizAttemptsRepository
	elearningUserRepo    repository.IELearningUserRepository
	quizAnswerRepo       repository.IQuizAnswerRepository
	contentProgressRepo  repository.IContentProgressRepository
	elearningUserService IELearningUserService
	examRepo             repository.IExamRepository
	supabase             supabase.Interface
}

func NewQuizService(quizConfigRepo repository.IQuizConfigurationRepository, contentRepo repository.IContentRepository, topicRepo repository.ITopicRepository, courseRepo repository.ICourseRepository, questionRepo repository.IQuestionRepository, optionRepo repository.IOptionRepository, contentBlockRepo repository.IContentBlockRepository, quizAttemptsRepo repository.IQuizAttemptsRepository, elearningUserRepo repository.IELearningUserRepository, quizAnswerRepo repository.IQuizAnswerRepository, contentProgressRepo repository.IContentProgressRepository, elearningUserService IELearningUserService, examRepo repository.IExamRepository, supabase supabase.Interface) IQuizService {
	return &QuizService{
		db:                   mariadb.Connection,
		quizConfigRepo:       quizConfigRepo,
		contentRepo:          contentRepo,
		topicRepo:            topicRepo,
		courseRepo:           courseRepo,
		questionRepo:         questionRepo,
		optionRepo:           optionRepo,
		contentBlockRepo:     contentBlockRepo,
		quizAttemptsRepo:     quizAttemptsRepo,
		elearningUserRepo:    elearningUserRepo,
		quizAnswerRepo:       quizAnswerRepo,
		contentProgressRepo:  contentProgressRepo,
		elearningUserService: elearningUserService,
		examRepo:             examRepo,
		supabase:             supabase,
	}
}

func (s *QuizService) ResumeQuiz(studentID, contentID uuid.UUID) (*model.ResumeQuizResponse, error) {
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

	attempt, err := s.quizAttemptsRepo.GetActiveAttempt(tx, contentID, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get quiz attempt")
	}
	if attempt == nil {
		return nil, apperrors.NotFound("no active quiz attempt found")
	}

	questions, err := s.questionRepo.GetQuestionByContentID(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get questions")
	}

	answers, err := s.quizAnswerRepo.GetAnswersByAttemptID(tx, attempt.AttemptID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get saved answers")
	}

	answerMap := make(map[uuid.UUID]*entity.QuizAnswer)
	for _, ans := range answers {
		answerMap[ans.QuestionID] = ans
	}

	var timeLimit *int
	var timeRemaining *int
	config, configErr := s.quizConfigRepo.GetConfig(tx, model.ConfigParam{
		ContentID: contentID,
	})
	if configErr == nil && config.TimeLimitMinutes != nil {
		timeLimit = config.TimeLimitMinutes
		elapsed := int(time.Since(attempt.StartedAt).Minutes())
		remaining := *timeLimit - elapsed
		if remaining < 0 {
			remaining = 0
		}
		timeRemaining = &remaining
	}

	var questionsWithAnswers []model.QuizQuestionWithAnswer
	for _, q := range questions {
		questionWithAnswer := model.QuizQuestionWithAnswer{
			QuestionID:   q.QuestionID,
			QuestionText: q.QuestionText,
			QuestionType: q.QuestionType,
			Points:       q.Points,
			Sequence:     q.Sequence,
			IsAnswered:   false,
		}

		if q.QuestionType == "matching" {
			var leftOptions []model.MatchingOption
			var rightOptions []model.MatchingOption

			for _, opt := range q.Options {
				if opt.Side != nil {
					switch *opt.Side {
					case "left":
						leftOptions = append(leftOptions, model.MatchingOption{
							OptionID:   opt.OptionID,
							OptionText: opt.OptionText,
						})
					case "right":
						rightOptions = append(rightOptions, model.MatchingOption{
							OptionID:   opt.OptionID,
							OptionText: opt.OptionText,
						})
					}
				}
			}

			questionWithAnswer.LeftOptions = leftOptions
			questionWithAnswer.RightOptions = rightOptions
		} else {
			var options []model.OptionDetail
			for _, opt := range q.Options {
				options = append(options, model.OptionDetail{
					OptionID:   opt.OptionID,
					OptionText: opt.OptionText,
					Sequence:   opt.Sequence,
				})
			}
			questionWithAnswer.Options = options
		}

		answer, isAnswered := answerMap[q.QuestionID]
		questionWithAnswer.IsAnswered = isAnswered

		if isAnswered {
			var savedAnswer []uuid.UUID

			if answer.SelectedOptionID != nil {
				savedAnswer = append(savedAnswer, *answer.SelectedOptionID)
			}

			if answer.SelectedOptions != nil && *answer.SelectedOptions != "" {
				var optionIDs []uuid.UUID
				if err := json.Unmarshal([]byte(*answer.SelectedOptions), &optionIDs); err == nil {
					savedAnswer = optionIDs
				}
			}

			questionWithAnswer.SavedAnswer = savedAnswer
		}

		questionsWithAnswers = append(questionsWithAnswers, questionWithAnswer)
	}

	return &model.ResumeQuizResponse{
		AttemptID:     attempt.AttemptID,
		ContentID:     contentID,
		Title:         content.Title,
		StartedAt:     attempt.StartedAt,
		TimeLimit:     timeLimit,
		TimeRemaining: timeRemaining,
		Questions:     questionsWithAnswers,
	}, nil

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

func (s *QuizService) AddQuestionToQuiz(teacherID, contentID uuid.UUID, file *multipart.FileHeader, param *model.AddQuestionToQuizRequest) (*model.AddQuestionToQuizResponse, error) {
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

	if err := helper.ValidateQuestionPayload(param.QuestionType, len(param.Options), len(param.MatchingPairs)); err != nil {
		return nil, apperrors.BadRequest(err.Error())
	}

	sequence, err := s.questionRepo.GetNextSequence(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get next sequence")
	}

	points := helper.GetQuestionPoints(param.Difficulty)

	var imageURL *string
	if file != nil {
		uploadedURL, err := s.supabase.UploadFile(file)
		if err != nil {
			return nil, apperrors.InternalServer("failed to upload image")
		}
		imageURL = &uploadedURL
	}

	question := &entity.Question{
		QuestionID:   uuid.New(),
		ContentID:    &contentID,
		BlockID:      nil,
		QuestionText: param.QuestionText,
		QuestionType: param.QuestionType,
		Difficulty:   param.Difficulty,
		Points:       points,
		Explanation:  param.Explanation,
		ImageURL:     imageURL,
		Sequence:     sequence,
	}

	err = s.questionRepo.CreateQuestion(tx, question)
	if err != nil {
		if imageURL != nil {
			_ = s.supabase.DeleteFile(*imageURL)
		}
		return nil, apperrors.InternalServer("failed to create question")
	}

	if param.QuestionType == "matching" {
		return s.createMatchingQuestion(tx, question, param)
	} else {
		return s.createRegulerQuestion(tx, question, param)
	}
}

func (s *QuizService) UpdateQuestion(teacherID, questionID uuid.UUID, file *multipart.FileHeader, removeImage bool, param *model.UpdateQuestionRequest) (*model.AddQuestionToQuizResponse, error) {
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

	var courseID uuid.UUID
	if question.ContentID != nil {
		content, err := s.contentRepo.GetContent(tx, model.ContentParam{ContentID: *question.ContentID})
		if err != nil {
			return nil, apperrors.InternalServer("failed to get content")
		}
		topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: content.TopicID})
		if err != nil {
			return nil, apperrors.InternalServer("failed to get topic")
		}
		courseID = topic.CourseID
	} else if question.BlockID != nil {
		block, err := s.contentBlockRepo.GetContentBlock(tx, model.GetContentBlock{
			ContentBlockID: *question.BlockID,
		})
		if err != nil {
			return nil, apperrors.InternalServer("failed to get block")
		}
		content, err := s.contentRepo.GetContent(tx, model.ContentParam{ContentID: block.ContentID})
		if err != nil {
			return nil, apperrors.InternalServer("failed to get content")
		}
		topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: content.TopicID})
		if err != nil {
			return nil, apperrors.InternalServer("failed to get topic")
		}
		courseID = topic.CourseID
	} else if question.ExamID != nil {
		exam, err := s.examRepo.GetExam(tx, model.ExamParam{ExamID: *question.ExamID})
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, apperrors.NotFound("exam not found")
			}
			return nil, apperrors.InternalServer("failed to get exam")
		}
		courseID = exam.CourseID
	} else {
		return nil, apperrors.BadRequest("question does not belong to any content, block, or exam")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, courseID, teacherID)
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
		question.Points = helper.GetQuestionPoints(*param.Difficulty)
	}
	if param.Explanation != nil {
		question.Explanation = param.Explanation
	}

	effectiveQuestionType := question.QuestionType
	if param.QuestionType != nil {
		effectiveQuestionType = *param.QuestionType
	}

	isQuestionTypeChanged := param.QuestionType != nil && *param.QuestionType != question.QuestionType
	hasPayloadUpdate := len(param.Options) > 0 || len(param.MatchingPairs) > 0

	if isQuestionTypeChanged && !hasPayloadUpdate {
		return nil, apperrors.BadRequest("options_json or matching_pairs_json is required when changing question type")
	}

	if hasPayloadUpdate {
		if err := helper.ValidateQuestionPayload(effectiveQuestionType, len(param.Options), len(param.MatchingPairs)); err != nil {
			return nil, apperrors.BadRequest(err.Error())
		}
	}

	if file != nil {
		newURL, err := s.supabase.UploadFile(file)
		if err != nil {
			return nil, apperrors.InternalServer("failed to upload image")
		}

		oldURL := question.ImageURL
		question.ImageURL = &newURL

		if oldURL != nil {
			defer func(url string) {
				_ = s.supabase.DeleteFile(url)
			}(*oldURL)
		}
	} else if removeImage {
		if question.ImageURL != nil {
			oldURL := *question.ImageURL
			question.ImageURL = nil
			defer func(url string) {
				_ = s.supabase.DeleteFile(url)
			}(oldURL)
		}
	}

	err = s.questionRepo.UpdateQuestion(tx, question)
	if err != nil {
		if file != nil && question.ImageURL != nil {
			_ = s.supabase.DeleteFile(*question.ImageURL)
		}
		return nil, apperrors.InternalServer("failed to update question")
	}

	if hasPayloadUpdate {
		err = s.optionRepo.DeleteOptionsByQuestionID(tx, questionID)
		if err != nil {
			return nil, apperrors.InternalServer("failed to delete old options")
		}

		addParam := &model.AddQuestionToQuizRequest{
			QuestionText:  question.QuestionText,
			QuestionType:  question.QuestionType,
			Difficulty:    question.Difficulty,
			Explanation:   question.Explanation,
			Options:       param.Options,
			MatchingPairs: param.MatchingPairs,
		}

		if effectiveQuestionType == "matching" {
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

	var courseID uuid.UUID
	if question.ContentID != nil {
		content, err := s.contentRepo.GetContent(tx, model.ContentParam{ContentID: *question.ContentID})
		if err != nil {
			return apperrors.InternalServer("failed to get content")
		}
		topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{TopicID: content.TopicID})
		if err != nil {
			return apperrors.InternalServer("failed to get topic")
		}
		courseID = topic.CourseID
	} else if question.BlockID != nil {
		block, err := s.contentBlockRepo.GetContentBlock(tx, model.GetContentBlock{
			ContentBlockID: *question.BlockID,
		})
		if err != nil {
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
		courseID = topic.CourseID
	} else if question.ExamID != nil {
		exam, err := s.examRepo.GetExam(tx, model.ExamParam{ExamID: *question.ExamID})
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return apperrors.NotFound("exam not found")
			}
			return apperrors.InternalServer("failed to get exam")
		}
		courseID = exam.CourseID
	} else {
		return apperrors.BadRequest("question does not belong to any content, block, or exam")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, courseID, teacherID)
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
	if question.ImageURL != nil {
		_ = s.supabase.DeleteFile(*question.ImageURL)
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
	var totalScore float64
	var passedCount int
	var attemptDetails []model.StudentAttemptDetail
	for _, attempt := range attempts {

		student, err := s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
			ElearningUserID: attempt.ElearningUserID,
		})
		if err != nil {
			continue
		}

		if attempt.Score != nil {
			totalScore += *attempt.Score
		}
		percentage := float64(*attempt.Score) / float64(attempt.TotalQuestion) * 100

		if percentage >= config.PassingScore {
			passedCount++
		}

		attemptDetails = append(attemptDetails, model.StudentAttemptDetail{
			AttemptID:      attempt.AttemptID,
			StudentID:      attempt.ElearningUserID,
			StudentName:    student.FirstName + " " + student.LastName,
			StudentEmail:   *student.Email,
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

func (s *QuizService) StartQuiz(studentID, contentID uuid.UUID) (*model.StartQuizResponse, error) {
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

	isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, topic.CourseID, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check enrollment")
	}

	if !isEnrolled {
		return nil, apperrors.BadRequest("student is not enrolled in this course")
	}

	activeAttempt, err := s.quizAttemptsRepo.GetActiveAttempt(tx, contentID, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get active attempt")
	}

	if activeAttempt != nil {
		return nil, apperrors.BadRequest("student is already in an active attempt")
	}

	config, err := s.quizConfigRepo.GetConfig(tx, model.ConfigParam{
		ContentID: contentID,
	})
	if err != nil {
		config = &entity.QuizConfiguration{
			QuestionsToShow:   0,
			IsRandomOrder:     false,
			IsRandomSelection: false,
			PassingScore:      60.0,
		}
	}

	allQuestion, err := s.questionRepo.GetQuestionByContentID(tx, contentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get questions")
	}

	if len(allQuestion) == 0 {
		return nil, apperrors.BadRequest("no questions found")
	}

	selectedQuestions := selectQuestions(allQuestion, config)

	if config.IsRandomOrder {
		selectedQuestions = shuffleQuestions(selectedQuestions)
	}

	totalPoints := 0
	for _, q := range selectedQuestions {
		totalPoints += q.Points
	}

	attempt := &entity.QuizAttempts{
		AttemptID:       uuid.New(),
		ContentID:       contentID,
		ElearningUserID: studentID,
		StartedAt:       time.Now(),
		FinishedAt:      nil,
		Score:           nil,
		TotalQuestion:   len(selectedQuestions),
		CorrectAnswer:   0,
	}

	err = s.quizAttemptsRepo.CreateAttempt(tx, attempt)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create attempt")
	}

	questionsForStudent := buildQuestionsForStudent(selectedQuestions, config.IsRandomOrder)

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.StartQuizResponse{
		AttemptID:      attempt.AttemptID,
		ContentID:      contentID,
		ContentTitle:   content.Title,
		TotalQuestions: len(selectedQuestions),
		TimeLimitMins:  config.TimeLimitMinutes,
		PassingScore:   config.PassingScore,
		StartedAt:      attempt.StartedAt,
		Questions:      questionsForStudent,
	}, nil
}

func (s *QuizService) SubmitAnswer(studentID, attemptID uuid.UUID, param *model.SubmitAnswerRequest) (*model.SubmitAnswerResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	attempt, err := s.quizAttemptsRepo.GetAttempt(tx, attemptID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("attempt not found")
		}
		return nil, apperrors.InternalServer("failed to get attempt")
	}

	if attempt.ElearningUserID != studentID {
		return nil, apperrors.Forbidden("this attempt does not belong to you")
	}

	if attempt.FinishedAt != nil {
		return nil, apperrors.BadRequest("quiz attempt already finished")
	}

	question, err := s.questionRepo.GetQuestion(tx, model.QuestionParam{QuestionID: param.QuestionID})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("question not found")
		}
		return nil, apperrors.InternalServer("failed to get question")
	}

	if question.ContentID == nil || *question.ContentID != attempt.ContentID {
		return nil, apperrors.BadRequest("question does not belong to this quiz")
	}

	isCorrect, pointsEarned := gradeAnswer(question, param)

	existingAnswer, err := s.quizAnswerRepo.GetAnswerByAttemptAndQuestion(tx, attemptID, param.QuestionID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check existing answer")
	}

	var answer *entity.QuizAnswer
	if existingAnswer != nil {
		existingAnswer.IsCorrect = isCorrect
		existingAnswer.SelectedOptionID = param.SelectedOptionID
		existingAnswer.SelectedOptions = convertToJSONString(param.SelectedOptionIDs, param.MatchingPairs)

		err = s.quizAnswerRepo.UpdateAnswer(tx, existingAnswer)
		if err != nil {
			return nil, apperrors.InternalServer("failed to update answer")
		}
		answer = existingAnswer
	} else {
		answer = &entity.QuizAnswer{
			AnswerID:         uuid.New(),
			AttemptID:        attemptID,
			QuestionID:       param.QuestionID,
			SelectedOptionID: param.SelectedOptionID,
			SelectedOptions:  convertToJSONString(param.SelectedOptionIDs, param.MatchingPairs),
			IsCorrect:        isCorrect,
		}

		err = s.quizAnswerRepo.CreateAnswer(tx, answer)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create answer")
		}
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.SubmitAnswerResponse{
		AnswerID:     answer.AnswerID,
		QuestionID:   param.QuestionID,
		IsCorrect:    isCorrect,
		PointsEarned: pointsEarned,
		MaxPoints:    question.Points,
		ShowFeedback: false,
	}, nil
}

func (s *QuizService) SubmitQuiz(studentID, attemptID uuid.UUID) (*model.SubmitQuizResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	attempt, err := s.quizAttemptsRepo.GetAttempt(tx, attemptID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("attempt not found")
		}
		return nil, apperrors.InternalServer("failed to get attempt")
	}

	if attempt.ElearningUserID != studentID {
		return nil, apperrors.Forbidden("this attempt does not belong to you")
	}

	if attempt.FinishedAt != nil {
		return nil, apperrors.BadRequest("quiz attempt already finished")
	}

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: attempt.ContentID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get content")
	}

	answers, err := s.quizAnswerRepo.GetAnswersByAttemptID(tx, attemptID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get answers")
	}

	questions, err := s.questionRepo.GetQuestionByContentID(tx, attempt.ContentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get question")
	}

	totalScore := 0
	maxScore := 0
	correctCount := 0

	questionMap := make(map[uuid.UUID]*entity.Question)
	for _, question := range questions {
		questionMap[question.QuestionID] = question
		maxScore += question.Points
	}

	for _, answer := range answers {
		if answer.IsCorrect {
			if question, exists := questionMap[answer.QuestionID]; exists {
				totalScore += question.Points
				correctCount++
			}
		}
	}

	scorePercentage := float64(0)
	if maxScore > 0 {
		scorePercentage = (float64(totalScore) / float64(maxScore)) * 100
	}

	config, err := s.quizConfigRepo.GetConfig(tx, model.ConfigParam{
		ContentID: attempt.ContentID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			config = getDefaultQuizConfig(attempt.ContentID)
		} else {
			return nil, apperrors.InternalServer("failed to get config")
		}
	}

	status := "failed"
	if scorePercentage >= config.PassingScore {
		status = "passed"
	}

	expGained := 0
	if status == "passed" {
		awarded, err := s.elearningUserService.AwardExp(tx, studentID, attempt.ContentID, 100, "quiz_pass")
		if err != nil {
			log.Printf("failed to award exp: %v", err)
		}
		if awarded {
			expGained = 100
		}
	}

	if status == "passed" {
		err = s.contentProgressRepo.MarkContentComplete(tx, studentID, attempt.ContentID)
		if err != nil {
			log.Printf("failed to mark content complete: %v", err)
		}
	}

	now := time.Now()
	attempt.FinishedAt = &now
	attempt.Score = &scorePercentage

	err = s.quizAttemptsRepo.UpdateAttempt(tx, attempt)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update attempt")
	}

	user, err := s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: studentID,
	})
	totalExp := 0
	if user != nil {
		totalExp = user.TotalExp
	}

	if err != nil {
		return nil, apperrors.InternalServer("failed to get user")
	}

	timeTaken := now.Sub(attempt.StartedAt)
	timeTakenStr := formatDuration(timeTaken)

	questionResults := buildQuestionResults(questions, answers)

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.SubmitQuizResponse{
		AttemptID:       attemptID,
		ContentID:       attempt.ContentID,
		ContentTitle:    content.Title,
		Score:           scorePercentage,
		MaxScore:        maxScore,
		PassingScore:    config.PassingScore,
		Status:          status,
		TotalQuestions:  len(questions),
		CorrectAnswers:  correctCount,
		FinishedAt:      now,
		TimeTaken:       timeTakenStr,
		TotalExp:        totalExp,
		ExpGained:       expGained,
		QuestionResults: questionResults,
	}, nil
}

func (s *QuizService) ViewQuizResult(studentID, attemptID uuid.UUID) (*model.ViewQuizResultResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	attempt, err := s.quizAttemptsRepo.GetAttempt(tx, attemptID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get attempt")
	}

	if attempt.ElearningUserID != studentID {
		return nil, apperrors.Forbidden("this attempt does not belong to you")
	}

	if attempt.FinishedAt == nil {
		return nil, apperrors.BadRequest("quiz attempt not finished")
	}

	content, err := s.contentRepo.GetContent(tx, model.ContentParam{
		ContentID: attempt.ContentID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get content")
	}

	answers, err := s.quizAnswerRepo.GetAnswersByAttemptID(tx, attemptID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get answers")
	}

	timeTaken := attempt.FinishedAt.Sub(attempt.StartedAt)
	avgTimePerQuestion := timeTaken / time.Duration(attempt.TotalQuestion)
	avgTimeStr := formatAnswerTime(avgTimePerQuestion)

	config, err := s.quizConfigRepo.GetConfig(tx, model.ConfigParam{
		ContentID: attempt.ContentID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get config")
	}

	status := "failed"
	if attempt.Score != nil && *attempt.Score >= config.PassingScore {
		status = "passed"
	}

	question, _ := s.questionRepo.GetQuestionByContentID(tx, attempt.ContentID)
	questionResults := buildQuestionResults(question, answers)

	user, err := s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: studentID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get user")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.ViewQuizResultResponse{
		AttemptID:         attemptID,
		ContentID:         attempt.ContentID,
		ContentTitle:      content.Title,
		Score:             *attempt.Score,
		PassingScore:      config.PassingScore,
		Status:            status,
		CorrectAnswers:    attempt.CorrectAnswer,
		TotalQuestions:    attempt.TotalQuestion,
		AverageAnswerTime: avgTimeStr,
		ExpGained:         100,
		TotalExp:          user.TotalExp,
		StartedAt:         attempt.StartedAt,
		FinishedAt:        *attempt.FinishedAt,
		TimeTaken:         formatDuration(timeTaken),
		QuestionResults:   questionResults,
	}, nil
}

func (s *QuizService) GetMyQuizAttempts(studentID uuid.UUID) ([]*model.GetMyQuizAttemptsResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	attempts, err := s.quizAttemptsRepo.GetAttemptsByStudent(tx, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get attempts")
	}

	var responses []*model.GetMyQuizAttemptsResponse
	for _, attempt := range attempts {
		content, err := s.contentRepo.GetContent(tx, model.ContentParam{
			ContentID: attempt.ContentID,
		})
		if err != nil {
			continue
		}

		topic, err := s.topicRepo.GetTopic(tx, model.TopicParam{
			TopicID: content.TopicID,
		})
		if err != nil {
			continue
		}

		course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
			CourseID: topic.CourseID,
		})
		if err != nil {
			continue
		}

		status := "in_progress"
		if attempt.FinishedAt != nil {
			status = "completed"
		}

		var timeLimitMinutes *int
		var timeRemainingMinutes *int

		config, err := s.quizConfigRepo.GetConfig(tx, model.ConfigParam{
			ContentID: attempt.ContentID,
		})

		if err == nil && config.TimeLimitMinutes != nil {
			timeLimitMinutes = config.TimeLimitMinutes

			if status == "in_progress" {
				elapsed := int(time.Since(attempt.StartedAt).Minutes())
				remaining := *timeLimitMinutes - elapsed

				if remaining <= 0 {
					status = "failed"
					zero := 0
					timeRemainingMinutes = &zero
				} else {
					timeRemainingMinutes = &remaining
				}
			}
		}

		questions, err := s.questionRepo.GetQuestionByContentID(tx, attempt.ContentID)
		if err != nil {
			continue
		}

		totalQuestions := len(questions)
		answers, err := s.quizAnswerRepo.GetAnswersByAttemptID(tx, attempt.AttemptID)
		if err != nil {
			answers = []*entity.QuizAnswer{}
		}

		answeredQuestions := len(answers)
		progressPercentage := 0.0
		if totalQuestions > 0 {
			progressPercentage = float64(answeredQuestions) / float64(totalQuestions) * 100
		}

		correctAnswers := 0
		for _, answer := range answers {
			if answer.IsCorrect {
				correctAnswers++
			}
		}

		timeElapsedMinutes := int(time.Since(attempt.StartedAt).Minutes())
		if attempt.FinishedAt != nil {
			timeElapsedMinutes = int(attempt.FinishedAt.Sub(attempt.StartedAt).Minutes())
		}

		responses = append(responses, &model.GetMyQuizAttemptsResponse{
			AttemptID:            attempt.AttemptID,
			ContentID:            attempt.ContentID,
			ContentTitle:         content.Title,
			CourseID:             course.CourseID,
			CourseName:           course.Name,
			TopicID:              topic.TopicID,
			TopicName:            topic.Name,
			Status:               status,
			StartedAt:            attempt.StartedAt,
			SubmittedAt:          attempt.FinishedAt,
			Score:                attempt.Score,
			TimeLimitMinutes:     timeLimitMinutes,
			TimeElapsedMinutes:   timeElapsedMinutes,
			TimeRemainingMinutes: timeRemainingMinutes,
			TotalQuestions:       totalQuestions,
			AnsweredQuestions:    answeredQuestions,
			CorrectAnswers:       correctAnswers,
			ProgressPercentage:   progressPercentage,
		})

	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return responses, nil
}

func (s *QuizService) ClearAnswer(studentID, attemptID uuid.UUID, questionID uuid.UUID) (*model.ClearAnswerResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	attempt, err := s.quizAttemptsRepo.GetAttempt(tx, attemptID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("attempt not found")
		}
		return nil, apperrors.InternalServer("failed to get attempt")
	}

	if attempt.ElearningUserID != studentID {
		return nil, apperrors.Forbidden("this attempt does not belong to you")
	}

	if attempt.FinishedAt != nil {
		return nil, apperrors.BadRequest("quiz attempt already finished")
	}

	question, err := s.questionRepo.GetQuestion(tx, model.QuestionParam{
		QuestionID: questionID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("question not found")
		}
		return nil, apperrors.InternalServer("failed to get question")
	}

	err = s.quizAnswerRepo.ClearAnswer(tx, attempt.AttemptID, question.QuestionID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to clear answer")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.ClearAnswerResponse{
		AttemptID:  attempt.AttemptID,
		QuestionID: question.QuestionID,
		IsAnswered: false,
	}, nil
}

func getDefaultQuizConfig(contentID uuid.UUID) *entity.QuizConfiguration {
	return &entity.QuizConfiguration{
		ContentID:            contentID,
		TotalQuestionsInBank: 0,
		QuestionsToShow:      0,
		IsRandomOrder:        false,
		IsRandomSelection:    false,
		PassingScore:         0.0,
		TimeLimitMinutes:     nil,
	}
}

func formatAnswerTime(d time.Duration) string {
	totalSeconds := int(d.Seconds())
	minutes := totalSeconds / 60
	seconds := totalSeconds % 60
	milliseconds := int(d.Milliseconds()) % 1000 / 10
	return fmt.Sprintf("%02d.%02d.%02d sec/question", minutes, seconds, milliseconds)
}

func buildQuestionResults(questions []*entity.Question, answers []*entity.QuizAnswer) []model.QuestionResult {
	results := make([]model.QuestionResult, 0)
	answerMap := make(map[uuid.UUID]*entity.QuizAnswer)

	for _, answer := range answers {
		answerMap[answer.QuestionID] = answer
	}
	for _, question := range questions {
		answer, answered := answerMap[question.QuestionID]
		result := model.QuestionResult{
			QuestionID:   question.QuestionID,
			QuestionText: question.QuestionText,
			QuestionType: question.QuestionType,
			MaxPoints:    question.Points,
		}
		if answered {
			result.IsCorrect = answer.IsCorrect
			if answer.IsCorrect {
				result.PointsEarned = question.Points
			} else {
				result.PointsEarned = 0
			}

			yourAnswer := buildAnswerString(question, answer)
			result.YourAnswer = &yourAnswer
		} else {
			result.IsCorrect = false
			result.PointsEarned = 0
			notAnswered := "Not answered"
			result.YourAnswer = &notAnswered
		}

		correctAnswer := buildCorrectAnswerString(question)
		result.CorrectAnswer = &correctAnswer

		if question.Explanation != nil {
			result.Explanation = question.Explanation
		}
		results = append(results, result)
	}
	return results
}

func buildAnswerString(question *entity.Question, answer *entity.QuizAnswer) string {
	switch question.QuestionType {
	case "single":
		if answer.SelectedOptionID != nil {
			for _, opt := range question.Options {
				if opt.OptionID == *answer.SelectedOptionID {
					return opt.OptionText
				}
			}
		}
		return "Not answered"
	case "multiple":
		if answer.SelectedOptions != nil {
			var selectedIDs []uuid.UUID
			json.Unmarshal([]byte(*answer.SelectedOptions), &selectedIDs)
			var texts []string
			for _, opt := range question.Options {
				for _, selectedID := range selectedIDs {
					if opt.OptionID == selectedID {
						texts = append(texts, opt.OptionText)
					}
				}
			}
			return strings.Join(texts, ", ")
		}
		return "Not answered"
	case "matching":
		if answer.SelectedOptions != nil {
			var pairs []model.MatchingPairAnswer
			json.Unmarshal([]byte(*answer.SelectedOptions), &pairs)
			var pairTexts []string
			for _, pair := range pairs {
				leftText := ""
				rightText := ""
				for _, opt := range question.Options {
					if opt.OptionID == pair.LeftOptionID {
						leftText = opt.OptionText
					}
					if opt.OptionID == pair.RightOptionID {
						rightText = opt.OptionText
					}
				}
				pairTexts = append(pairTexts, fmt.Sprintf("%s → %s", leftText, rightText))
			}
			return strings.Join(pairTexts, "; ")
		}
		return "Not answered"
	}
	return "Unknown"
}

func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60
	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	} else if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}

func buildCorrectAnswerString(question *entity.Question) string {
	switch question.QuestionType {
	case "single":
		for _, opt := range question.Options {
			if opt.IsCorrect != nil && *opt.IsCorrect {
				return opt.OptionText
			}
		}
	case "multiple":
		var texts []string
		for _, opt := range question.Options {
			if opt.IsCorrect != nil && *opt.IsCorrect {
				texts = append(texts, opt.OptionText)
			}
		}
		return strings.Join(texts, ", ")
	case "matching":
		pairs := make(map[string]string)
		for _, opt := range question.Options {
			if opt.Side != nil && *opt.Side == "left" && opt.MatchingPair != nil {
				for _, rightOpt := range question.Options {
					if rightOpt.MatchingPair != nil && *rightOpt.MatchingPair == *opt.MatchingPair {
						if rightOpt.Side != nil && *rightOpt.Side == "right" {
							pairs[opt.OptionText] = rightOpt.OptionText
							break
						}
					}
				}
			}
		}
		var pairTexts []string
		for left, right := range pairs {
			pairTexts = append(pairTexts, fmt.Sprintf("%s → %s", left, right))
		}
		return strings.Join(pairTexts, "; ")
	}
	return "Unknown"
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
		ImageURL:     question.ImageURL,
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
			PairID:        pairID,
			LeftText:      pair.LeftText,
			RightText:     pair.RightText,
			LeftOptionID:  leftOption.OptionID,
			RightOptionID: rightOption.OptionID,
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
		ImageURL:      question.ImageURL,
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

func selectQuestions(allQuestions []*entity.Question, config *entity.QuizConfiguration) []*entity.Question {
	if config.QuestionsToShow == 0 || config.QuestionsToShow >= len(allQuestions) {
		return allQuestions
	}

	if config.IsRandomSelection {
		return randomSelect(allQuestions, config.QuestionsToShow)
	}

	return allQuestions[:config.QuestionsToShow]
}

func randomSelect(questions []*entity.Question, count int) []*entity.Question {
	rand.Seed(time.Now().UnixNano())

	questionsCopy := make([]*entity.Question, len(questions))
	copy(questionsCopy, questions)

	rand.Shuffle(len(questionsCopy), func(i, j int) {
		questionsCopy[i], questionsCopy[j] = questionsCopy[j], questionsCopy[i]
	})

	return questionsCopy[:count]
}

func shuffleQuestions(questions []*entity.Question) []*entity.Question {
	rand.Seed(time.Now().UnixNano())

	shuffled := make([]*entity.Question, len(questions))
	copy(shuffled, questions)

	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	return shuffled
}

func buildQuestionsForStudent(questions []*entity.Question, shuffleOptions bool) []model.QuestionForQuiz {
	var result []model.QuestionForQuiz

	for i, q := range questions {
		question := model.QuestionForQuiz{
			QuestionID:   q.QuestionID,
			QuestionText: q.QuestionText,
			QuestionType: q.QuestionType,
			Difficulty:   q.Difficulty,
			Points:       q.Points,
			ImageURL:     q.ImageURL,
			Sequence:     i + 1,
		}

		if q.QuestionType == "matching" {
			var leftOpts, rightOpts []model.MatchingOption

			for _, opt := range q.Options {
				if opt.Side != nil {
					matchOpt := model.MatchingOption{
						OptionID:   opt.OptionID,
						OptionText: opt.OptionText,
					}

					if *opt.Side == "left" {
						leftOpts = append(leftOpts, matchOpt)
					} else {
						rightOpts = append(rightOpts, matchOpt)
					}
				}
			}

			rightOpts = shuffleMatchingOptions(rightOpts)

			question.LeftOptions = leftOpts
			question.RightOptions = rightOpts
		} else {
			var options []model.OptionForQuiz

			for _, opt := range q.Options {
				options = append(options, model.OptionForQuiz{
					OptionID:   opt.OptionID,
					OptionText: opt.OptionText,
					Sequence:   opt.Sequence,
				})
			}

			if shuffleOptions {
				options = shuffleOptionsForQuiz(options)
			}

			question.Options = options
		}

		result = append(result, question)
	}

	return result
}

func shuffleMatchingOptions(options []model.MatchingOption) []model.MatchingOption {
	rand.Seed(time.Now().UnixNano())

	shuffled := make([]model.MatchingOption, len(options))
	copy(shuffled, options)

	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	return shuffled
}

func shuffleOptionsForQuiz(options []model.OptionForQuiz) []model.OptionForQuiz {
	rand.Seed(time.Now().UnixNano())

	shuffled := make([]model.OptionForQuiz, len(options))
	copy(shuffled, options)

	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	for i := range shuffled {
		shuffled[i].Sequence = i + 1
	}

	return shuffled
}

func gradeAnswer(question *entity.Question, answer *model.SubmitAnswerRequest) (bool, int) {
	switch question.QuestionType {
	case "single":
		return gradeSingleChoice(question, answer)
	case "multiple":
		return gradeMultipleChoice(question, answer)
	case "matching":
		return gradeMatching(question, answer)
	default:
		return false, 0
	}
}

func gradeSingleChoice(question *entity.Question, answer *model.SubmitAnswerRequest) (bool, int) {
	if answer.SelectedOptionID == nil {
		return false, 0
	}

	for _, opt := range question.Options {
		if opt.OptionID == *answer.SelectedOptionID {
			if opt.IsCorrect != nil && *opt.IsCorrect {
				return true, question.Points
			}
			return false, 0
		}
	}

	return false, 0
}

func gradeMultipleChoice(question *entity.Question, answer *model.SubmitAnswerRequest) (bool, int) {
	if len(answer.SelectedOptionIDs) == 0 {
		return false, 0
	}

	correctIDs := make(map[uuid.UUID]bool)
	for _, opt := range question.Options {
		if opt.IsCorrect != nil && *opt.IsCorrect {
			correctIDs[opt.OptionID] = true
		}
	}

	if len(answer.SelectedOptionIDs) != len(correctIDs) {
		return false, 0
	}

	for _, selectedID := range answer.SelectedOptionIDs {
		if !correctIDs[selectedID] {
			return false, 0
		}
	}

	return true, question.Points
}

func gradeMatching(question *entity.Question, answer *model.SubmitAnswerRequest) (bool, int) {
	if len(answer.MatchingPairs) == 0 {
		return false, 0
	}

	correctPairs := make(map[uuid.UUID]uuid.UUID)
	for _, opt := range question.Options {
		if opt.Side != nil && *opt.Side == "left" && opt.MatchingPair != nil {
			for _, rightOpt := range question.Options {
				if rightOpt.MatchingPair != nil && *rightOpt.MatchingPair == *opt.MatchingPair {
					if rightOpt.Side != nil && *rightOpt.Side == "right" {
						correctPairs[opt.OptionID] = rightOpt.OptionID
						break
					}
				}
			}
		}
	}

	if len(answer.MatchingPairs) != len(correctPairs) {
		return false, 0
	}

	for _, pair := range answer.MatchingPairs {
		correctRightID, exists := correctPairs[pair.LeftOptionID]
		if !exists || correctRightID != pair.RightOptionID {
			return false, 0
		}
	}

	return true, question.Points
}

func convertToJSONString(optionIDs []uuid.UUID, matchingPairs []model.MatchingPairAnswer) *string {
	var jsonBytes []byte
	var err error

	if len(optionIDs) > 0 {
		jsonBytes, err = json.Marshal(optionIDs)
		if err != nil {
			return nil
		}
	} else if len(matchingPairs) > 0 {
		jsonBytes, err = json.Marshal(matchingPairs)
		if err != nil {
			return nil
		}
	} else {
		return nil
	}

	jsonStr := string(jsonBytes)
	return &jsonStr
}
