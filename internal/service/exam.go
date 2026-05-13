package service

import (
	"encoding/json"
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	apperrors "github.com/azmiagr/lms-project/pkg/errors"
	"github.com/azmiagr/lms-project/pkg/helper"
	"github.com/azmiagr/lms-project/pkg/supabase"
	"math/rand"
	"mime/multipart"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IExamService interface {
	CreateExam(teacherID, courseID uuid.UUID, param *model.CreateExamRequest) (*model.ExamResponse, error)
	AddQuestionToExam(teacherID, examID uuid.UUID, file *multipart.FileHeader, param *model.AddQuestionToQuizRequest) (*model.AddQuestionToQuizResponse, error)
	UpdateExam(teacherID, examID uuid.UUID, param *model.UpdateExamRequest) (*model.ExamResponse, error)
	DeleteExam(teacherID, examID uuid.UUID) error
	ViewExamResults(teacherID, examID uuid.UUID) (*model.ViewExamResultsResponse, error)
	AccessExam(studentID uuid.UUID, examCode string) (*model.AccessExamResponse, error)
	StartExamAttempt(studentID, examID uuid.UUID) (*model.StartExamResponse, error)
	SubmitExamAnswer(studentID, attemptID uuid.UUID, param *model.SubmitExamAnswerRequest) (*model.SubmitExamAnswerResponse, error)
	ResumeExam(studentID, examID uuid.UUID) (*model.ResumeExamResponse, error)
	SubmitExamFinal(studentID, attemptID uuid.UUID) (*model.SubmitExamFinalResponse, error)
	ViewExamResult(studentID, attemptID uuid.UUID) (*model.ViewExamResultResponse, error)
	GetMyExamAttempts(studentID uuid.UUID) (*model.GetMyExamAttemptsResponse, error)
	RecordTabSwitch(studentID, attemptID uuid.UUID) (*model.RecordTabSwitchResponse, error)
	GetExamDashboard(examID uuid.UUID, limit int) (*model.AdminExamDashboardResponse, error)
	GetUpcomingExam() (*model.UpcomingExamResponse, error)
	GetCourseExam(teacherID, courseID uuid.UUID) ([]*model.GetCourseExamResponse, error)
	GetExamDetailsForTeacher(teacherID, examID uuid.UUID) (*model.GetExamDetailsTeacherResponse, error)
	GetAllExams() ([]*model.GetAllExamsResponse, error)
	GetDisqualifiedParticipants(examID uuid.UUID) (*model.GetDisqualifiedParticipantsResponse, error)
	GetCheatingReport(examID uuid.UUID) (*model.GetCheatingReportResponse, error)
	GetExamParticipants(examID uuid.UUID) ([]*model.GetAllElearningUserResponse, error)
	ClearAnswerExam(studentID, attemptID uuid.UUID, questionID uuid.UUID) (*model.ClearAnswerResponse, error)
}

type ExamService struct {
	db                  *gorm.DB
	examRepo            repository.IExamRepository
	courseRepo          repository.ICourseRepository
	questionRepo        repository.IQuestionRepository
	optionRepo          repository.IOptionRepository
	elearningUserRepo   repository.IELearningUserRepository
	topicRepo           repository.ITopicRepository
	contentProgressRepo repository.IContentProgressRepository
	contentRepo         repository.IContentRepository
	examAnswerRepo      repository.IExamAnswerRepository
	schoolRepo          repository.ISchoolRepository
	tabSwitchRepo       repository.ITabSwitchRepository
	examAttemptRepo     repository.IExamAttemptRepository
	supabase            supabase.Interface
}

func NewExamService(examRepo repository.IExamRepository, courseRepo repository.ICourseRepository, questionRepo repository.IQuestionRepository, optionRepo repository.IOptionRepository, elearningUserRepo repository.IELearningUserRepository, topicRepo repository.ITopicRepository, contentProgressRepo repository.IContentProgressRepository, contentRepo repository.IContentRepository, examAnswerRepo repository.IExamAnswerRepository, schoolRepo repository.ISchoolRepository, tabSwitchRepo repository.ITabSwitchRepository, examAttemptRepo repository.IExamAttemptRepository, supabase supabase.Interface) IExamService {
	return &ExamService{
		db:                  mariadb.Connection,
		examRepo:            examRepo,
		courseRepo:          courseRepo,
		questionRepo:        questionRepo,
		optionRepo:          optionRepo,
		elearningUserRepo:   elearningUserRepo,
		topicRepo:           topicRepo,
		contentProgressRepo: contentProgressRepo,
		contentRepo:         contentRepo,
		examAnswerRepo:      examAnswerRepo,
		schoolRepo:          schoolRepo,
		tabSwitchRepo:       tabSwitchRepo,
		examAttemptRepo:     examAttemptRepo,
		supabase:            supabase,
	}
}

func (s *ExamService) CreateExam(teacherID, courseID uuid.UUID, param *model.CreateExamRequest) (*model.ExamResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
		CourseID: courseID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("course not found")
		}
		return nil, apperrors.InternalServer("failed to get course")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, course.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("user is not teaching this course")
	}

	if param.StartTime != nil && param.EndTime != nil {
		if param.EndTime.Before(*param.StartTime) {
			return nil, apperrors.BadRequest("end_time must be after start_time")
		}
	}

	examCode, err := s.generateExamCode(tx)
	if err != nil {
		return nil, err
	}

	maxAttempts := 1
	if param.MaxAttempts != nil {
		maxAttempts = *param.MaxAttempts
	}

	exam := &entity.Exam{
		ExamID:               uuid.New(),
		CourseID:             courseID,
		Title:                param.Title,
		Description:          *param.Description,
		ExamCode:             examCode,
		Duration:             param.Duration,
		PassingScore:         param.PassingScore,
		StartTime:            param.StartTime,
		EndTime:              param.EndTime,
		MaxAttempts:          maxAttempts,
		TotalQuestionsInBank: 0,
		QuestionsToShow:      param.QuestionsToShow,
		IsRandomOrder:        param.IsRandomOrder,
		IsRandomSelection:    param.IsRandomSelection,
	}

	err = s.examRepo.CreateExam(tx, exam)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create exam")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.ExamResponse{
		ExamID:               exam.ExamID,
		CourseID:             exam.CourseID,
		Title:                exam.Title,
		Description:          &exam.Description,
		ExamCode:             exam.ExamCode,
		Duration:             exam.Duration,
		PassingScore:         float64(exam.PassingScore),
		StartTime:            exam.StartTime,
		EndTime:              exam.EndTime,
		MaxAttempts:          exam.MaxAttempts,
		TotalQuestionsInBank: exam.TotalQuestionsInBank,
		QuestionsToShow:      exam.QuestionsToShow,
		IsRandomOrder:        exam.IsRandomOrder,
		IsRandomSelection:    exam.IsRandomSelection,
		CreatedAt:            exam.CreatedAt,
		UpdatedAt:            exam.UpdatedAt,
	}, nil
}

func (s *ExamService) AddQuestionToExam(teacherID, examID uuid.UUID, file *multipart.FileHeader, param *model.AddQuestionToQuizRequest) (*model.AddQuestionToQuizResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: examID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("exam not found")
		}
		return nil, apperrors.InternalServer("failed to get exam")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, exam.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("user is not teaching this course")
	}

	validTypes := map[string]bool{
		"single":   true,
		"multiple": true,
		"matching": true,
	}

	if !validTypes[param.QuestionType] {
		return nil, apperrors.BadRequest("invalid question type")
	}

	if err := helper.ValidateQuestionPayload(param.QuestionType, len(param.Options), len(param.MatchingPairs)); err != nil {
		return nil, apperrors.BadRequest(err.Error())
	}

	points := helper.GetQuestionPoints(param.Difficulty)

	existingQuestions, _ := s.questionRepo.GetQuestionByExamID(tx, examID)
	sequence := len(existingQuestions) + 1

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
		ExamID:       &examID,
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

	exam.TotalQuestionsInBank++
	err = s.examRepo.UpdateExam(tx, exam)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update exam")
	}

	if param.QuestionType == "matching" {
		return s.createMatchingQuestion(tx, question, param)
	} else {
		return s.createRegularQuestion(tx, question, param)
	}
}

func (s *ExamService) UpdateExam(teacherID, examID uuid.UUID, param *model.UpdateExamRequest) (*model.ExamResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: examID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("exam not found")
		}
		return nil, apperrors.InternalServer("failed to get exam")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, exam.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("user is not teaching this course")
	}

	if param.Title != nil {
		exam.Title = *param.Title
	}
	if param.Description != nil {
		exam.Description = *param.Description
	}
	if param.Duration != nil {
		exam.Duration = *param.Duration
	}
	if param.PassingScore != nil {
		exam.PassingScore = *param.PassingScore
	}
	if param.StartTime != nil {
		exam.StartTime = param.StartTime
	}
	if param.EndTime != nil {
		exam.EndTime = param.EndTime
	}
	if param.MaxAttempts != nil {
		exam.MaxAttempts = *param.MaxAttempts
	}
	if param.QuestionsToShow != nil {
		exam.QuestionsToShow = *param.QuestionsToShow
	}
	if param.IsRandomOrder != nil {
		exam.IsRandomOrder = *param.IsRandomOrder
	}
	if param.IsRandomSelection != nil {
		exam.IsRandomSelection = *param.IsRandomSelection
	}

	if exam.StartTime != nil && exam.EndTime != nil {
		if exam.EndTime.Before(*exam.StartTime) {
			return nil, apperrors.BadRequest("end_time must be after start_time")
		}
	}

	err = s.examRepo.UpdateExam(tx, exam)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update exam")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.ExamResponse{
		ExamID:               exam.ExamID,
		CourseID:             exam.CourseID,
		Title:                exam.Title,
		Description:          &exam.Description,
		ExamCode:             exam.ExamCode,
		Duration:             exam.Duration,
		PassingScore:         exam.PassingScore,
		StartTime:            exam.StartTime,
		EndTime:              exam.EndTime,
		MaxAttempts:          exam.MaxAttempts,
		TotalQuestionsInBank: exam.TotalQuestionsInBank,
		QuestionsToShow:      exam.QuestionsToShow,
		IsRandomOrder:        exam.IsRandomOrder,
		IsRandomSelection:    exam.IsRandomSelection,
		CreatedAt:            exam.CreatedAt,
		UpdatedAt:            exam.UpdatedAt,
	}, nil
}

func (s *ExamService) DeleteExam(teacherID, examID uuid.UUID) error {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: examID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("exam not found")
		}
		return apperrors.InternalServer("failed to get exam")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, exam.CourseID, teacherID)
	if err != nil {
		return apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return apperrors.Forbidden("user is not teaching this course")
	}

	questions, err := s.questionRepo.GetQuestionByExamID(tx, examID)
	if err != nil {
		return apperrors.InternalServer("failed to get questions")
	}

	fileURLs := make([]string, 0)
	for _, question := range questions {
		if question.ImageURL != nil {
			fileURLs = append(fileURLs, *question.ImageURL)
		}
	}

	err = s.examRepo.DeleteExam(tx, examID)
	if err != nil {
		return apperrors.InternalServer("failed to delete exam")
	}

	err = tx.Commit().Error
	if err != nil {
		return apperrors.InternalServer("failed to commit transaction")
	}

	if len(fileURLs) > 0 {
		_ = s.supabase.DeleteMultipleFiles(fileURLs)
	}

	return nil
}

func (s *ExamService) ViewExamResults(teacherID, examID uuid.UUID) (*model.ViewExamResultsResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: examID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("exam not found")
		}
		return nil, apperrors.InternalServer("failed to get exam")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, exam.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is teaching")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("user is not teaching this course")
	}

	attempts, err := s.examRepo.GetExamAttempts(tx, examID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get exam attempts")
	}

	studentIDMap := make(map[uuid.UUID]bool)
	for _, attempt := range attempts {
		studentIDMap[attempt.ElearningUserID] = true
	}

	studentIDs := make([]uuid.UUID, 0, len(studentIDMap))
	for studentID := range studentIDMap {
		studentIDs = append(studentIDs, studentID)
	}

	students, err := s.elearningUserRepo.GetUsersByIDs(tx, studentIDs)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get users")
	}

	studentMap := make(map[uuid.UUID]*entity.ELearningUser)
	for _, user := range students {
		studentMap[user.ElearningUserID] = user
	}

	attemptResponses := make([]model.StudentExamAttempt, 0)

	attemptCountMap := make(map[uuid.UUID]int)
	for _, attempt := range attempts {
		attemptCountMap[attempt.ElearningUserID]++
	}

	for _, attempt := range attempts {
		student := studentMap[attempt.ElearningUserID]
		if student == nil {
			continue
		}

		status := "in_progress"
		if attempt.SubmittedAt != nil {
			if attempt.Score != nil && *attempt.Score >= exam.PassingScore {
				status = "passed"
			} else {
				status = "failed"
			}
		}

		var teamName *string
		if student.Team != nil {
			teamName = &student.Team.Name
		}

		attemptResponses = append(attemptResponses, model.StudentExamAttempt{
			StudentID:    student.ElearningUserID,
			StudentName:  student.FirstName + " " + student.LastName,
			StudentEmail: *student.Email,
			TeamName:     teamName,
			AttemptID:    attempt.AttemptID,
			Score:        attempt.Score,
			Status:       status,
			AttemptCount: attemptCountMap[student.ElearningUserID],
			StartedAt:    attempt.StartedAt,
			FinishedAt:   attempt.SubmittedAt,
		})
	}

	stats := calculateExamStatistics(attempts, exam.PassingScore)

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.ViewExamResultsResponse{
		ExamID:       exam.ExamID,
		ExamTitle:    exam.Title,
		PassingScore: exam.PassingScore,
		Statistics:   stats,
		Attempts:     attemptResponses,
	}, nil

}

func (s *ExamService) AccessExam(studentID uuid.UUID, examCode string) (*model.AccessExamResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamCode: examCode,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("exam not found")
		}
		return nil, apperrors.InternalServer("failed to get exam")
	}

	isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, exam.CourseID, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is enrolled")
	}

	if !isEnrolled {
		return nil, apperrors.Forbidden("user is not enrolled in this course")
	}

	course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
		CourseID: exam.CourseID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get course")
	}

	now := time.Now()
	if exam.StartTime != nil && now.Before(*exam.StartTime) {
		return nil, apperrors.BadRequest("exam has not started yet")
	}
	if exam.EndTime != nil && now.After(*exam.EndTime) {
		return nil, apperrors.BadRequest("exam has ended")
	}

	attemptsUsed, err := s.examRepo.CountUserExamAttempts(tx, exam.ExamID, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to count attempts")
	}

	attemptsLeft := exam.MaxAttempts - attemptsUsed
	if attemptsLeft < 0 {
		attemptsLeft = 0
	}

	if attemptsUsed >= exam.MaxAttempts {
		return nil, apperrors.BadRequest("maximum attempts reached")
	}

	questions, err := s.questionRepo.GetQuestionByExamID(tx, exam.ExamID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get questions")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	canStart := attemptsLeft > 0
	message := "You can start the exam"
	if !canStart {
		message = "You cannot start the exam at this time"
	}

	return &model.AccessExamResponse{
		ExamID:         exam.ExamID,
		CourseID:       exam.CourseID,
		CourseName:     course.Name,
		Title:          exam.Title,
		Description:    &exam.Description,
		Duration:       exam.Duration,
		PassingScore:   exam.PassingScore,
		TotalQuestions: len(questions),
		StartTime:      exam.StartTime,
		EndTime:        exam.EndTime,
		MaxAttempts:    exam.MaxAttempts,
		AttemptsUsed:   attemptsUsed,
		AttemptsLeft:   attemptsLeft,
		CanStart:       canStart,
		Message:        message,
	}, nil

}

func (s *ExamService) StartExamAttempt(studentID, examID uuid.UUID) (*model.StartExamResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: examID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("exam not found")
		}
		return nil, apperrors.InternalServer("failed to get exam")
	}

	isEnrolled, err := s.courseRepo.IsUserEnrolled(tx, exam.CourseID, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if user is enrolled")
	}

	if !isEnrolled {
		return nil, apperrors.Forbidden("user is not enrolled in this course")
	}

	activeAttempt, err := s.examRepo.GetActiveExamAttempt(tx, examID, studentID)
	if err == nil && activeAttempt != nil {
		return nil, apperrors.BadRequest("you have an active attempt")
	}

	attemptsUsed, _ := s.examRepo.CountUserExamAttempts(tx, examID, studentID)
	if attemptsUsed >= exam.MaxAttempts {
		return nil, apperrors.BadRequest("maximum attempts reached")
	}

	now := time.Now()
	if exam.StartTime != nil && now.Before(*exam.StartTime) {
		return nil, apperrors.BadRequest("exam has not started yet")
	}
	if exam.EndTime != nil && now.After(*exam.EndTime) {
		return nil, apperrors.BadRequest("exam has ended")
	}

	questions, err := s.questionRepo.GetQuestionByExamID(tx, examID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get questions")
	}

	if len(questions) == 0 {
		return nil, apperrors.BadRequest("exam has no questions")
	}

	selectedQuestions := s.selectExamQuestions(questions, exam)

	attemptID := uuid.New()
	startedAt := time.Now()

	attempt := &entity.ExamAttempt{
		AttemptID:       attemptID,
		ExamID:          examID,
		ElearningUserID: studentID,
		TotalQuestion:   len(selectedQuestions),
		StartedAt:       startedAt,
		Score:           nil,
		SubmittedAt:     nil,
	}

	err = s.examRepo.CreateExamAttempt(tx, attempt)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create attempt")
	}

	attemptQuestions := buildAttemptQuestions(attemptID, selectedQuestions)
	err = s.examAttemptRepo.CreateAttemptQuestions(tx, attemptQuestions)
	if err != nil {
		return nil, apperrors.InternalServer("failed to create attempt questions")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	questionViews := make([]model.ExamQuestionView, 0)
	for i, q := range selectedQuestions {
		optionViews := make([]model.ExamOptionView, 0)
		for _, opt := range q.Options {
			optionViews = append(optionViews, model.ExamOptionView{
				OptionID:     opt.OptionID,
				OptionText:   opt.OptionText,
				Side:         opt.Side,
				MatchingPair: opt.MatchingPair,
				Sequence:     opt.Sequence,
			})
		}

		questionViews = append(questionViews, model.ExamQuestionView{
			QuestionID:   q.QuestionID,
			QuestionText: q.QuestionText,
			QuestionType: q.QuestionType,
			Points:       q.Points,
			ImageURL:     q.ImageURL,
			Sequence:     i + 1,
			Options:      optionViews,
		})
	}

	endsAt := startedAt.Add(time.Duration(exam.Duration) * time.Minute)

	tabSwitchCount, _ := s.tabSwitchRepo.CountTabSwitches(tx, attemptID)

	return &model.StartExamResponse{
		AttemptID: attemptID,
		ExamID:    examID,
		Title:     exam.Title,
		Duration:  exam.Duration,
		StartedAt: startedAt,
		EndsAt:    endsAt,
		Questions: questionViews,
		LivesInfo: model.LivesInfo{
			LivesRemaining: attempt.LiveRemaining,
			TabSwitches:    int(tabSwitchCount),
			IsDisqualified: attempt.IsDisqualified,
		},
	}, nil

}

func (s *ExamService) SubmitExamAnswer(studentID, attemptID uuid.UUID, param *model.SubmitExamAnswerRequest) (*model.SubmitExamAnswerResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	attempt, err := s.examRepo.GetExamAttempt(tx, attemptID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("attempt not found")
		}
		return nil, apperrors.InternalServer("failed to get attempt")
	}

	if attempt.ElearningUserID != studentID {
		return nil, apperrors.Forbidden("this is not your attempt")
	}

	if attempt.SubmittedAt != nil {
		return nil, apperrors.BadRequest("attempt already submitted")
	}

	question, err := s.questionRepo.GetQuestion(tx, model.QuestionParam{
		QuestionID: param.QuestionID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("question not found")
		}
		return nil, apperrors.InternalServer("failed to get question")
	}
	if question.ExamID == nil || *question.ExamID != attempt.ExamID {
		return nil, apperrors.BadRequest("question does not belong to this exam")
	}

	attemptQuestions, err := s.getQuestionsForAttempt(tx, attempt)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get attempt questions")
	}
	if !containsQuestion(attemptQuestions, param.QuestionID) {
		return nil, apperrors.BadRequest("question does not belong to this attempt")
	}

	var selectedOptionsJSON *string
	if len(param.SelectedOptionID) > 0 {
		jsonBytes, _ := json.Marshal(param.SelectedOptionID)
		jsonStr := string(jsonBytes)
		selectedOptionsJSON = &jsonStr
	}

	existingAnswer, err := s.examAnswerRepo.GetAnswerByAttemptAndQuestion(tx, attemptID, param.QuestionID)
	if err == gorm.ErrRecordNotFound {
		answer := &entity.ExamAnswer{
			AnswerID:        uuid.New(),
			AttemptID:       attemptID,
			QuestionID:      param.QuestionID,
			SelectedOptions: selectedOptionsJSON,
			IsCorrect:       false,
		}
		err = s.examAnswerRepo.CreateExamAnswer(tx, answer)
		if err != nil {
			return nil, apperrors.InternalServer("failed to save answer")
		}
		err = tx.Commit().Error
		if err != nil {
			return nil, apperrors.InternalServer("failed to commit transaction")
		}
		return &model.SubmitExamAnswerResponse{
			AnswerID:   answer.AnswerID,
			QuestionID: param.QuestionID,
			Saved:      true,
			Message:    "answer saved successfully",
		}, nil
	}

	existingAnswer.SelectedOptions = selectedOptionsJSON
	err = s.examAnswerRepo.UpdateExamAnswer(tx, existingAnswer)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update answer")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}
	return &model.SubmitExamAnswerResponse{
		AnswerID:   existingAnswer.AnswerID,
		QuestionID: param.QuestionID,
		Saved:      true,
		Message:    "answer updated successfully",
	}, nil

}

func (s *ExamService) ResumeExam(studentID uuid.UUID, examID uuid.UUID) (*model.ResumeExamResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: examID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("exam not found")
		}
		return nil, apperrors.InternalServer("failed to get exam")
	}

	attempt, err := s.examRepo.GetActiveExamAttempt(tx, examID, studentID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("attempt not found")
		}
		return nil, apperrors.InternalServer("failed to get attempt")
	}

	questions, err := s.getQuestionsForAttempt(tx, attempt)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get questions")
	}

	answers, err := s.examAnswerRepo.GetAnswersByAttemptID(tx, attempt.AttemptID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get answers")
	}

	answerMap := make(map[uuid.UUID]*entity.ExamAnswer)
	for _, answer := range answers {
		answerMap[answer.QuestionID] = answer
	}

	questionViews := make([]model.ExamQuestionWithAnswer, 0)
	for i, q := range questions {
		questionView := model.ExamQuestionWithAnswer{
			QuestionID:   q.QuestionID,
			QuestionText: q.QuestionText,
			QuestionType: q.QuestionType,
			Points:       q.Points,
			ImageURL:     q.ImageURL,
			Sequence:     i + 1,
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

			questionView.LeftOptions = leftOptions
			questionView.RightOptions = rightOptions
		} else {
			optionViews := make([]model.ExamOptionView, 0)
			for _, opt := range q.Options {
				optionViews = append(optionViews, model.ExamOptionView{
					OptionID:   opt.OptionID,
					OptionText: opt.OptionText,
					Sequence:   opt.Sequence,
				})
			}
			questionView.Options = optionViews
		}

		var savedAnswer []uuid.UUID
		if answer, exists := answerMap[q.QuestionID]; exists {
			if answer.SelectedOptions != nil {
				json.Unmarshal([]byte(*answer.SelectedOptions), &savedAnswer)
				questionView.IsAnswered = len(savedAnswer) > 0
			}
		}
		questionView.SavedAnswer = savedAnswer

		questionViews = append(questionViews, questionView)
	}

	endsAt := attempt.StartedAt.Add(time.Duration(exam.Duration) * time.Minute)
	now := time.Now()
	timeRemaining := int(endsAt.Sub(now).Seconds())
	if timeRemaining < 0 {
		timeRemaining = 0
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	tabSwitchCount, _ := s.tabSwitchRepo.CountTabSwitches(tx, attempt.AttemptID)

	return &model.ResumeExamResponse{
		AttemptID:     attempt.AttemptID,
		ExamID:        examID,
		Title:         exam.Title,
		Duration:      exam.Duration,
		StartedAt:     attempt.StartedAt,
		EndsAt:        endsAt,
		TimeRemaining: timeRemaining,
		Questions:     questionViews,
		LivesInfo: model.LivesInfo{
			LivesRemaining: attempt.LiveRemaining,
			TabSwitches:    int(tabSwitchCount),
			IsDisqualified: attempt.IsDisqualified,
		},
	}, nil
}

func (s *ExamService) SubmitExamFinal(studentID, attemptID uuid.UUID) (*model.SubmitExamFinalResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	attempt, err := s.examRepo.GetExamAttempt(tx, attemptID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("attempt not found")
		}
		return nil, apperrors.InternalServer("failed to get attempt")
	}

	if attempt.IsDisqualified {
		return nil, apperrors.Forbidden("attempt is disqualified")
	}

	if attempt.ElearningUserID != studentID {
		return nil, apperrors.Forbidden("user is not authorized to submit this attempt")
	}

	if attempt.SubmittedAt != nil {
		return nil, apperrors.BadRequest("attempt already submitted")
	}

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: attempt.ExamID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("exam not found")
		}
		return nil, apperrors.InternalServer("failed to get exam")
	}

	questions, err := s.getQuestionsForAttempt(tx, attempt)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get questions")
	}

	answers, err := s.examAnswerRepo.GetAnswersByAttemptID(tx, attemptID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get answers")
	}

	answerMap := make(map[uuid.UUID]*entity.ExamAnswer)
	for _, answer := range answers {
		answerMap[answer.QuestionID] = answer
	}

	var totalPoints int
	var earnedPoints float64
	questionResults := make([]model.ExamQuestionResult, 0)

	for _, question := range questions {
		totalPoints += question.Points

		answer, hasAnswer := answerMap[question.QuestionID]
		if !hasAnswer {
			questionResults = append(questionResults, model.ExamQuestionResult{
				QuestionID:   question.QuestionID,
				QuestionText: question.QuestionText,
				QuestionType: question.QuestionType,
				Points:       question.Points,
				ImageURL:     question.ImageURL,
				IsCorrect:    false,
				PointsEarned: 0,
			})
			continue
		}

		isCorrect, points := s.gradeQuestion(question, answer)
		earnedPoints += points

		answer.IsCorrect = isCorrect
		s.examAnswerRepo.UpdateExamAnswer(tx, answer)

		questionResults = append(questionResults, model.ExamQuestionResult{
			QuestionID:   question.QuestionID,
			QuestionText: question.QuestionText,
			QuestionType: question.QuestionType,
			Points:       question.Points,
			ImageURL:     question.ImageURL,
			IsCorrect:    isCorrect,
			PointsEarned: points,
		})
	}

	var finalScore float64
	if totalPoints > 0 {
		finalScore = (earnedPoints / float64(totalPoints)) * 100
	}

	status := "failed"
	if finalScore >= exam.PassingScore {
		status = "passed"
	}

	now := time.Now()
	attempt.Score = &finalScore
	attempt.SubmittedAt = &now

	err = s.examRepo.UpdateExamAttempt(tx, attempt)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update attempt")
	}
	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.SubmitExamFinalResponse{
		AttemptID:       attemptID,
		ExamID:          attempt.ExamID,
		Score:           finalScore,
		TotalPoints:     totalPoints,
		PassingScore:    exam.PassingScore,
		Status:          status,
		SubmittedAt:     now,
		QuestionResults: questionResults,
	}, nil
}

func (s *ExamService) ViewExamResult(studentID, attemptID uuid.UUID) (*model.ViewExamResultResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	attempt, err := s.examRepo.GetExamAttempt(tx, attemptID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("attempt not found")
		}
		return nil, apperrors.InternalServer("failed to get attempt")
	}

	if attempt.ElearningUserID != studentID {
		return nil, apperrors.Forbidden("this is not your attempt")
	}

	if attempt.SubmittedAt == nil {
		return nil, apperrors.BadRequest("exam not submitted yet")
	}

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: attempt.ExamID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get exam")
	}

	questions, err := s.getQuestionsForAttempt(tx, attempt)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get questions")
	}

	answers, err := s.examAnswerRepo.GetAnswersByAttemptID(tx, attemptID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get answers")
	}

	answerMap := make(map[uuid.UUID]*entity.ExamAnswer)
	for _, answer := range answers {
		answerMap[answer.QuestionID] = answer
	}

	var totalPoints int
	var earnedPoints float64
	questionDetails := make([]model.ExamQuestionDetailResult, 0)

	for _, question := range questions {
		totalPoints += question.Points

		// Get student's answer
		var yourAnswer []uuid.UUID
		var pointsEarned float64
		var isCorrect bool

		if answer, exists := answerMap[question.QuestionID]; exists {
			if answer.SelectedOptions != nil {
				json.Unmarshal([]byte(*answer.SelectedOptions), &yourAnswer)
			}
			isCorrect, pointsEarned = s.gradeQuestion(question, answer)
			earnedPoints += pointsEarned
		}

		correctAnswer := s.getCorrectAnswer(question)

		optionViews := make([]model.ExamResultOptionView, 0)
		for _, opt := range question.Options {
			isOptCorrect := false
			if opt.IsCorrect != nil {
				isOptCorrect = *opt.IsCorrect
			}

			optionViews = append(optionViews, model.ExamResultOptionView{
				OptionID:     opt.OptionID,
				OptionText:   opt.OptionText,
				IsCorrect:    isOptCorrect,
				Side:         opt.Side,
				MatchingPair: opt.MatchingPair,
			})
		}

		questionDetails = append(questionDetails, model.ExamQuestionDetailResult{
			QuestionID:    question.QuestionID,
			QuestionText:  question.QuestionText,
			QuestionType:  question.QuestionType,
			Points:        question.Points,
			ImageURL:      question.ImageURL,
			PointsEarned:  pointsEarned,
			IsCorrect:     isCorrect,
			YourAnswer:    yourAnswer,
			CorrectAnswer: correctAnswer,
			Options:       optionViews,
		})
	}

	duration := 0
	if attempt.SubmittedAt != nil {
		duration = int(attempt.SubmittedAt.Sub(attempt.StartedAt).Minutes())
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	status := "failed"
	if attempt.Score != nil && *attempt.Score >= exam.PassingScore {
		status = "passed"
	}

	return &model.ViewExamResultResponse{
		AttemptID:       attemptID,
		ExamID:          attempt.ExamID,
		ExamTitle:       exam.Title,
		Score:           *attempt.Score,
		TotalPoints:     totalPoints,
		EarnedPoints:    earnedPoints,
		PassingScore:    exam.PassingScore,
		Status:          status,
		StartedAt:       attempt.StartedAt,
		SubmittedAt:     *attempt.SubmittedAt,
		Duration:        duration,
		QuestionDetails: questionDetails,
	}, nil

}

func (s *ExamService) GetMyExamAttempts(studentID uuid.UUID) (*model.GetMyExamAttemptsResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	attempts, err := s.examRepo.GetUserExamAttempts(tx, studentID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get attempts")
	}

	examIDs := make([]uuid.UUID, 0)
	examIDMap := make(map[uuid.UUID]bool)
	for _, attempt := range attempts {
		if !examIDMap[attempt.ExamID] {
			examIDs = append(examIDs, attempt.ExamID)
			examIDMap[attempt.ExamID] = true
		}
	}

	examMap := make(map[uuid.UUID]*entity.Exam)
	for _, examID := range examIDs {
		exam, err := s.examRepo.GetExam(tx, model.ExamParam{
			ExamID: examID,
		})
		if err == nil {
			examMap[examID] = exam
		}
	}

	courseIDs := make([]uuid.UUID, 0)
	courseIDMap := make(map[uuid.UUID]bool)
	for _, exam := range examMap {
		if !courseIDMap[exam.CourseID] {
			courseIDs = append(courseIDs, exam.CourseID)
			courseIDMap[exam.CourseID] = true
		}
	}

	courseMap := make(map[uuid.UUID]*entity.Course)
	for _, courseID := range courseIDs {
		course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
			CourseID: courseID,
		})
		if err == nil {
			courseMap[courseID] = course
		}
	}

	attemptSummaries := make([]model.ExamAttemptSummary, 0)
	for _, attempt := range attempts {
		exam, examExists := examMap[attempt.ExamID]
		if !examExists {
			continue
		}

		course, courseExists := courseMap[exam.CourseID]
		if !courseExists {
			continue
		}

		status := "in_progress"
		if attempt.SubmittedAt != nil {
			if attempt.Score != nil && *attempt.Score >= exam.PassingScore {
				status = "passed"
			} else {
				status = "failed"
			}
		}

		attemptSummaries = append(attemptSummaries, model.ExamAttemptSummary{
			AttemptID:    attempt.AttemptID,
			ExamID:       exam.ExamID,
			ExamTitle:    exam.Title,
			CourseID:     course.CourseID,
			CourseName:   course.Name,
			Score:        attempt.Score,
			PassingScore: exam.PassingScore,
			Status:       status,
			StartedAt:    attempt.StartedAt,
			EndedAt:      exam.EndTime,
			SubmittedAt:  attempt.SubmittedAt,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.GetMyExamAttemptsResponse{
		Attempts: attemptSummaries,
		Total:    len(attemptSummaries),
	}, nil
}

func (s *ExamService) RecordTabSwitch(userID, attemptID uuid.UUID) (*model.RecordTabSwitchResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	attempt, err := s.examRepo.GetExamAttempt(tx, attemptID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("attempt not found")
		}
		return nil, apperrors.InternalServer("failed to record tab switch")
	}

	if attempt.ElearningUserID != userID {
		return nil, apperrors.Forbidden("not your attempt")
	}

	if attempt.Status == "submitted" {
		return nil, apperrors.BadRequest("exam already submitted")
	}

	if attempt.IsDisqualified {
		return nil, apperrors.BadRequest("already disqualified")
	}

	count, err := s.tabSwitchRepo.CountTabSwitches(tx, attemptID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to count tab switches")
	}
	tabSwitch := &entity.TabSwitch{
		TabSwitchID: uuid.New(),
		AttemptID:   attemptID,
		SwitchAt:    time.Now(),
	}
	err = s.tabSwitchRepo.CreateTabSwitch(tx, tabSwitch)
	if err != nil {
		return nil, apperrors.InternalServer("failed to record tab switch")
	}

	if attempt.LiveRemaining > 0 {
		attempt.LiveRemaining--
	}

	newCount := int(count) + 1
	maxTabSwitches := 3

	if newCount >= maxTabSwitches {
		attempt.IsDisqualified = true
		now := time.Now()
		attempt.DisqualifiedAt = &now
		attempt.DisqualificationReason = "Exceeded tab switch limit"

		attempt.Status = "submitted"
		attempt.SubmittedAt = &now
	}

	err = s.examRepo.UpdateExamAttempt(tx, attempt)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update attempt")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	warningMessage := ""
	if attempt.IsDisqualified {
		warningMessage = "Ujian Anda telah didiskualifikasi karena terlalu banyak pindah tab"
	} else if attempt.LiveRemaining == 2 {
		warningMessage = "Peringatan: Anda memiliki 2 nyawa tersisa"
	} else if attempt.LiveRemaining == 1 {
		warningMessage = "Peringatan Terakhir: Anda hanya memiliki 1 nyawa tersisa!"
	}

	var disqualificationReason *string
	if attempt.IsDisqualified && attempt.DisqualificationReason != "" {
		disqualificationReason = &attempt.DisqualificationReason
	}

	return &model.RecordTabSwitchResponse{
		LivesRemaining:         attempt.LiveRemaining,
		TabSwitches:            newCount,
		IsDisqualified:         attempt.IsDisqualified,
		WarningMessage:         warningMessage,
		DisqualificationReason: disqualificationReason,
	}, nil
}

func (s *ExamService) GetExamDashboard(examID uuid.UUID, limit int) (*model.AdminExamDashboardResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: examID,
	})
	if err != nil {
		return nil, apperrors.InternalServer("failed to get exam")
	}

	total, disqualified, cheating, err := s.examRepo.GetExamDashboardMetrics(tx, examID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get dashboard metrics")
	}

	leaderboard, err := s.examRepo.GetExamLeaderboard(tx, examID, limit)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get leaderboard")
	}

	return &model.AdminExamDashboardResponse{
		ExamID:                   exam.ExamID,
		ExamTitle:                exam.Title,
		TotalParticipants:        total,
		DisqualifiedParticipants: disqualified,
		CheatingReports:          cheating,
		Leaderboard:              leaderboard,
	}, nil

}

func (s *ExamService) GetUpcomingExam() (*model.UpcomingExamResponse, error) {
	var (
		pastExams     []model.ExamSummary
		ongoingExams  *model.ExamSummary
		upcomingExams []model.ExamSummary
	)

	tx := s.db.Begin()
	defer tx.Rollback()

	exams, err := s.examRepo.GetUpcomingExam(tx)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("upcoming exam not found")
		}
		return nil, apperrors.InternalServer("failed to get upcoming exam")
	}

	now := time.Now()

	for _, exam := range exams {
		summary := model.ExamSummary{
			Title:   exam.Title,
			StartAt: *exam.StartTime,
		}

		if now.After(*exam.EndTime) {
			summary.Status = "ended"
			pastExams = append(pastExams, summary)
		} else if now.After(*exam.StartTime) && now.Before(*exam.EndTime) {
			summary.Status = "ongoing"
			if ongoingExams == nil {
				ongoingExams = &summary
			}
		} else {
			summary.Status = "upcoming"
			upcomingExams = append(upcomingExams, summary)
		}
	}

	if len(pastExams) > 2 {
		pastExams = pastExams[len(pastExams)-2:]
	}

	for i, j := 0, len(pastExams)-1; i < j; i, j = i+1, j-1 {
		pastExams[i], pastExams[j] = pastExams[j], pastExams[i]
	}

	if len(upcomingExams) > 2 {
		upcomingExams = upcomingExams[:2]
	}
	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.UpcomingExamResponse{
		PastExams:     pastExams,
		OngoingExams:  ongoingExams,
		UpcomingExams: upcomingExams,
	}, nil
}

func (s *ExamService) GetCourseExam(teacherID, courseID uuid.UUID) ([]*model.GetCourseExamResponse, error) {
	var responses []*model.GetCourseExamResponse

	tx := s.db.Begin()
	defer tx.Rollback()

	course, err := s.courseRepo.GetCourse(tx, model.GetCourse{
		CourseID: courseID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("course not found")
		}
		return nil, apperrors.InternalServer("failed to get course")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, course.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if teacher is teaching course")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("teacher is not teaching course")
	}

	exams, err := s.examRepo.GetCourseExam(tx, courseID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get course exam")
	}

	for _, exam := range exams {
		var description *string
		if exam.Description != "" {
			description = &exam.Description
		}

		responses = append(responses, &model.GetCourseExamResponse{
			ExamID:      exam.ExamID,
			ExamName:    exam.Title,
			Description: description,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return responses, nil
}

func (s *ExamService) GetExamDetailsForTeacher(teacherID, examID uuid.UUID) (*model.GetExamDetailsTeacherResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: examID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("exam not found")
		}
		return nil, apperrors.InternalServer("failed to get exam")
	}

	isTeaching, err := s.courseRepo.IsUserTeaching(tx, exam.CourseID, teacherID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to check if teacher is teaching course")
	}

	if !isTeaching {
		return nil, apperrors.Forbidden("teacher is not teaching course")
	}

	questions, err := s.questionRepo.GetQuestionByExamID(tx, exam.ExamID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get questions")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	questionDetails := make([]model.ExamQuestionDetailForTeacher, 0)
	for _, q := range questions {
		options := make([]model.ExamOptionDetailTeacher, 0)

		for _, opt := range q.Options {
			optionDetail := model.ExamOptionDetailTeacher{
				OptionID:   opt.OptionID,
				OptionText: opt.OptionText,
				Sequence:   opt.Sequence,
			}
			if q.QuestionType == "matching" {
				optionDetail.Side = opt.Side
				optionDetail.MatchingPair = opt.MatchingPair
			} else {
				optionDetail.IsCorrect = opt.IsCorrect
			}
			options = append(options, optionDetail)
		}
		questionDetails = append(questionDetails, model.ExamQuestionDetailForTeacher{
			QuestionID:   q.QuestionID,
			QuestionText: q.QuestionText,
			QuestionType: q.QuestionType,
			Difficulty:   q.Difficulty,
			Points:       q.Points,
			ImageURL:     q.ImageURL,
			Sequence:     q.Sequence,
			Explanation:  q.Explanation,
			Options:      options,
		})
	}

	return &model.GetExamDetailsTeacherResponse{
		ExamID:               exam.ExamID,
		CourseID:             exam.CourseID,
		Title:                exam.Title,
		Description:          &exam.Description,
		ExamCode:             exam.ExamCode,
		Duration:             exam.Duration,
		PassingScore:         exam.PassingScore,
		StartTime:            exam.StartTime,
		EndTime:              exam.EndTime,
		MaxAttempts:          exam.MaxAttempts,
		TotalQuestionsInBank: exam.TotalQuestionsInBank,
		QuestionsToShow:      exam.QuestionsToShow,
		IsRandomOrder:        exam.IsRandomOrder,
		IsRandomSelection:    exam.IsRandomSelection,
		CreatedAt:            exam.CreatedAt,
		UpdatedAt:            exam.UpdatedAt,
		Questions:            questionDetails,
	}, nil
}

func (s *ExamService) GetAllExams() ([]*model.GetAllExamsResponse, error) {
	var examsResponse []*model.GetAllExamsResponse

	tx := s.db.Begin()
	defer tx.Rollback()

	exams, err := s.examRepo.GetAllExams(tx)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get all exams")
	}

	for _, exam := range exams {
		examsResponse = append(examsResponse, &model.GetAllExamsResponse{
			ExamID: exam.ExamID,
			Title:  exam.Title,
		})
	}

	return examsResponse, nil
}

func (s *ExamService) GetDisqualifiedParticipants(examID uuid.UUID) (*model.GetDisqualifiedParticipantsResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: examID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("exam not found")
		}
		return nil, apperrors.InternalServer("failed to get exam")
	}

	attempts, err := s.examRepo.GetDisqualifiedParticipants(tx, exam.ExamID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get disqualified participants")
	}

	var participants []model.DisqualifiedParticipant
	for _, attempt := range attempts {
		student, err := s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
			ElearningUserID: attempt.ElearningUserID,
		})
		if err != nil {
			continue
		}

		var teamName string
		if student.Team != nil {
			teamName = student.Team.Name
		}

		var schoolName string
		if student.SchoolID != nil {
			school, _ := s.schoolRepo.GetSchool(tx, model.SchoolParam{
				SchoolID: *student.SchoolID,
			})
			if school != nil {
				schoolName = school.Name
			}
		}

		var details []model.TabSwitchDetail
		for i, ts := range attempt.TabSwitches {
			elapsed := ts.SwitchAt.Sub(attempt.StartedAt)
			details = append(details, model.TabSwitchDetail{
				SwitchNumber: i + 1,
				SwitchedAt:   ts.SwitchAt,
				TimeElapsed:  formatDuration(elapsed),
			})
		}

		participants = append(participants, model.DisqualifiedParticipant{
			TeamName:               teamName,
			School:                 schoolName,
			AttemptID:              attempt.AttemptID,
			TotalTabSwitches:       len(attempt.TabSwitches),
			TabSwitchDetails:       details,
			DisqualifiedAt:         attempt.DisqualifiedAt,
			DisqualificationReason: attempt.DisqualificationReason,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.GetDisqualifiedParticipantsResponse{
		ExamID:                   examID,
		Title:                    exam.Title,
		TotalDisqualified:        len(participants),
		DisqualifiedParticipants: participants,
	}, nil

}

func (s *ExamService) GetCheatingReport(examID uuid.UUID) (*model.GetCheatingReportResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: examID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("exam not found")
		}
		return nil, apperrors.InternalServer("failed to get exam")
	}

	attempts, err := s.examRepo.GetSuspiciousAttempts(tx, examID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get suspicious attempts")
	}

	var suspicious []model.SuspiciousAttempt
	for _, attempt := range attempts {
		if len(attempt.TabSwitches) == 0 {
			continue
		}

		student, err := s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
			ElearningUserID: attempt.ElearningUserID,
		})
		if err != nil {
			continue
		}

		var teamName, schoolName string
		if student.Team != nil {
			teamName = student.Team.Name
		}
		if student.SchoolID != nil {
			school, _ := s.schoolRepo.GetSchool(tx, model.SchoolParam{
				SchoolID: *student.SchoolID,
			})
			if school != nil {
				schoolName = school.Name
			}
		}

		var details []model.TabSwitchDetail
		for i, ts := range attempt.TabSwitches {
			elapsed := ts.SwitchAt.Sub(attempt.StartedAt)
			details = append(details, model.TabSwitchDetail{
				SwitchNumber: i + 1,
				SwitchedAt:   ts.SwitchAt,
				TimeElapsed:  formatDuration(elapsed),
			})
		}

		suspicious = append(suspicious, model.SuspiciousAttempt{
			TeamName:         teamName,
			School:           schoolName,
			TabSwitches:      len(attempt.TabSwitches),
			TabSwitchDetails: details,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.GetCheatingReportResponse{
		ExamID:             examID,
		ExamTitle:          exam.Title,
		TotalSuspicious:    len(suspicious),
		SuspiciousAttempts: suspicious,
	}, nil
}

func (s *ExamService) GetExamParticipants(examID uuid.UUID) ([]*model.GetAllElearningUserResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	exam, err := s.examRepo.GetExam(tx, model.ExamParam{
		ExamID: examID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("exam not found")
		}
		return nil, apperrors.InternalServer("failed to get exam")
	}

	participants, err := s.examRepo.GetExamParticipants(tx, exam.ExamID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get participants")
	}

	var responses []*model.GetAllElearningUserResponse
	for _, participant := range participants {
		teamName := ""
		var teamMembers []model.MembersResponse

		if participant.Team != nil {
			teamName = participant.Team.Name

			for _, member := range participant.Team.TeamMembers {
				teamMembers = append(teamMembers, model.MembersResponse{
					TeamMemberID: member.TeamMemberID,
					Name:         member.Name,
				})
			}
		}

		schoolName := ""
		if participant.SchoolID != nil {
			school, err := s.schoolRepo.GetSchool(tx, model.SchoolParam{
				SchoolID: *participant.SchoolID,
			})
			if err == nil {
				schoolName = school.Name
			}
		}

		responses = append(responses, &model.GetAllElearningUserResponse{
			ElearningUserID: participant.ElearningUserID,
			LeaderName:      participant.FirstName + " " + participant.LastName,
			TeamName:        teamName,
			School:          schoolName,
			TeamMembers:     teamMembers,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return responses, nil
}

func (s *ExamService) ClearAnswerExam(studentID, attemptID uuid.UUID, questionID uuid.UUID) (*model.ClearAnswerResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	attempt, err := s.examAttemptRepo.GetAttempt(tx, model.ExamAttemptParam{
		AttemptID: attemptID,
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("attempt not found")
		}
		return nil, apperrors.InternalServer("failed to get attempt")
	}

	if attempt.ElearningUserID != studentID {
		return nil, apperrors.Forbidden("this is not your attempt")
	}

	if attempt.SubmittedAt != nil {
		return nil, apperrors.BadRequest("attempt already submitted")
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
	if question.ExamID == nil || *question.ExamID != attempt.ExamID {
		return nil, apperrors.BadRequest("question does not belong to this exam")
	}

	attemptQuestions, err := s.getQuestionsForAttempt(tx, attempt)
	if err != nil {
		return nil, apperrors.InternalServer("failed to get attempt questions")
	}
	if !containsQuestion(attemptQuestions, questionID) {
		return nil, apperrors.BadRequest("question does not belong to this attempt")
	}

	err = s.examAnswerRepo.ClearAnswer(tx, attempt.AttemptID, question.QuestionID)
	if err != nil {
		return nil, apperrors.InternalServer("failed to clear answer")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.ClearAnswerResponse{
		AttemptID:  attemptID,
		QuestionID: questionID,
		IsAnswered: false,
	}, nil
}

func (s *ExamService) getCorrectAnswer(question *entity.Question) []uuid.UUID {
	correctAnswer := make([]uuid.UUID, 0)

	switch question.QuestionType {
	case "single", "multiple":
		for _, opt := range question.Options {
			if opt.IsCorrect != nil && *opt.IsCorrect {
				correctAnswer = append(correctAnswer, opt.OptionID)
			}
		}
	case "matching":
		for _, opt := range question.Options {
			if opt.Side != nil && *opt.Side == "left" {
				correctAnswer = append(correctAnswer, opt.OptionID)
				if opt.MatchingPair != nil {
					for _, rightOpt := range question.Options {
						if rightOpt.Side != nil && *rightOpt.Side == "right" &&
							rightOpt.MatchingPair != nil && *rightOpt.MatchingPair == *opt.MatchingPair {
							correctAnswer = append(correctAnswer, rightOpt.OptionID)
							break
						}
					}
				}
			}
		}
	}

	return correctAnswer
}

func (s *ExamService) gradeQuestion(question *entity.Question, answer *entity.ExamAnswer) (bool, float64) {
	if answer.SelectedOptions == nil {
		return false, 0
	}

	var selectedOptions []uuid.UUID
	if err := json.Unmarshal([]byte(*answer.SelectedOptions), &selectedOptions); err != nil {
		return false, -1
	}

	if len(selectedOptions) == 0 {
		return false, 0
	}

	switch question.QuestionType {
	case "single":
		return s.gradeSingleChoice(question, selectedOptions)
	case "multiple":
		return s.gradeMultipleChoice(question, selectedOptions)
	case "matching":
		return s.gradeMatching(question, selectedOptions)
	default:
		return false, -1
	}
}
func (s *ExamService) gradeSingleChoice(question *entity.Question, selectedOptions []uuid.UUID) (bool, float64) {
	if len(selectedOptions) == 0 {
		return false, 0
	}

	if len(selectedOptions) != 1 {
		return false, -1
	}

	selectedID := selectedOptions[0]
	for _, option := range question.Options {
		if option.OptionID == selectedID && *option.IsCorrect {
			return true, float64(question.Points)
		}
	}
	return false, -1
}
func (s *ExamService) gradeMultipleChoice(question *entity.Question, selectedOptions []uuid.UUID) (bool, float64) {
	if len(selectedOptions) == 0 {
		return false, 0
	}

	correctOptions := make(map[uuid.UUID]bool)
	for _, option := range question.Options {
		if *option.IsCorrect {
			correctOptions[option.OptionID] = true
		}
	}

	if len(selectedOptions) != len(correctOptions) {
		return false, -1
	}

	for _, selectedID := range selectedOptions {
		if !correctOptions[selectedID] {
			return false, -1
		}
	}

	return true, float64(question.Points)
}
func (s *ExamService) gradeMatching(question *entity.Question, selectedOptions []uuid.UUID) (bool, float64) {
	if len(selectedOptions) == 0 {
		return false, 0
	}

	if len(selectedOptions)%2 != 0 {
		return false, -1
	}

	correctPairs := make(map[uuid.UUID]uuid.UUID)
	for _, option := range question.Options {
		if option.Side != nil && *option.Side == "left" && option.MatchingPair != nil {
			for _, rightOpt := range question.Options {
				if rightOpt.Side != nil && *rightOpt.Side == "right" &&
					rightOpt.MatchingPair != nil && *rightOpt.MatchingPair == *option.MatchingPair {
					correctPairs[option.OptionID] = rightOpt.OptionID
					break
				}
			}
		}
	}

	for i := 0; i < len(selectedOptions); i += 2 {
		leftID := selectedOptions[i]
		rightID := selectedOptions[i+1]

		if correctRight, exists := correctPairs[leftID]; !exists || correctRight != rightID {
			return false, -1
		}
	}

	if len(selectedOptions)/2 != len(correctPairs) {
		return false, -1
	}

	return true, float64(question.Points)
}

func calculateExamStatistics(attempts []*entity.ExamAttempt, passingScore float64) model.ExamStatistics {
	stats := model.ExamStatistics{
		TotalAttempts: len(attempts),
	}

	if len(attempts) == 0 {
		return stats
	}

	var totalScore float64
	var scoreCount int
	var highestScore float64
	var lowestScore float64 = 100.0
	var passedCount int
	var failedCount int

	studentMap := make(map[uuid.UUID]bool)

	for _, attempt := range attempts {
		studentMap[attempt.ElearningUserID] = true

		if attempt.Score != nil {
			score := *attempt.Score
			totalScore += score
			scoreCount++

			if score > highestScore {
				highestScore = score
			}
			if score < lowestScore {
				lowestScore = score
			}

			if score >= passingScore {
				passedCount++
			} else {
				failedCount++
			}
		}
	}

	stats.TotalStudents = len(studentMap)

	if scoreCount > 0 {
		stats.AverageScore = totalScore / float64(scoreCount)
		stats.HighestScore = highestScore
		stats.LowestScore = lowestScore
		stats.PassedStudents = passedCount
		stats.FailedStudents = failedCount
		stats.PassRate = (float64(passedCount) / float64(scoreCount)) * 100
	}

	return stats
}

func (s *ExamService) createRegularQuestion(tx *gorm.DB, question *entity.Question, param *model.AddQuestionToQuizRequest) (*model.AddQuestionToQuizResponse, error) {
	options := make([]entity.Option, 0)
	for i, optReq := range param.Options {
		option := entity.Option{
			OptionID:   uuid.New(),
			QuestionID: question.QuestionID,
			OptionText: optReq.Text,
			IsCorrect:  &optReq.IsCorrect,
			Sequence:   i + 1,
		}

		err := s.optionRepo.CreateOption(tx, &option)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create option")
		}

		options = append(options, option)
	}

	err := tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	optionResponses := make([]model.OptionDetail, len(options))
	for i, opt := range options {
		optionResponses[i] = model.OptionDetail{
			OptionID:   opt.OptionID,
			OptionText: opt.OptionText,
			Sequence:   opt.Sequence,
		}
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
		Options:      optionResponses,
	}, nil
}

func (s *ExamService) createMatchingQuestion(tx *gorm.DB, question *entity.Question, param *model.AddQuestionToQuizRequest) (*model.AddQuestionToQuizResponse, error) {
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

func (s *ExamService) selectExamQuestions(allQuestions []*entity.Question, exam *entity.Exam) []*entity.Question {
	questionsToShow := exam.QuestionsToShow
	if questionsToShow == 0 || questionsToShow > len(allQuestions) {
		questionsToShow = len(allQuestions)
	}

	var selectedQuestions []*entity.Question

	if exam.IsRandomSelection {
		shuffled := make([]*entity.Question, len(allQuestions))
		copy(shuffled, allQuestions)
		rand.Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})
		selectedQuestions = shuffled[:questionsToShow]
	} else {
		selectedQuestions = allQuestions[:questionsToShow]
	}

	if exam.IsRandomOrder && !exam.IsRandomSelection {
		rand.Shuffle(len(selectedQuestions), func(i, j int) {
			selectedQuestions[i], selectedQuestions[j] = selectedQuestions[j], selectedQuestions[i]
		})
	}

	return selectedQuestions
}

func (s *ExamService) getQuestionsForAttempt(tx *gorm.DB, attempt *entity.ExamAttempt) ([]*entity.Question, error) {
	attemptQuestions, err := s.examAttemptRepo.GetAttemptQuestionsByAttemptID(tx, attempt.AttemptID)
	if err != nil {
		return nil, err
	}

	if len(attemptQuestions) > 0 {
		questions := make([]*entity.Question, 0, len(attemptQuestions))
		for _, attemptQuestion := range attemptQuestions {
			question, err := s.questionRepo.GetQuestion(tx, model.QuestionParam{
				QuestionID: attemptQuestion.QuestionID,
			})
			if err != nil {
				return nil, err
			}

			questions = append(questions, question)
		}

		return questions, nil
	}

	allQuestions, err := s.questionRepo.GetQuestionByExamID(tx, attempt.ExamID)
	if err != nil {
		return nil, err
	}

	totalQuestions := attempt.TotalQuestion
	if totalQuestions <= 0 || totalQuestions > len(allQuestions) {
		totalQuestions = len(allQuestions)
	}

	return allQuestions[:totalQuestions], nil
}

func buildAttemptQuestions(attemptID uuid.UUID, questions []*entity.Question) []*entity.AttemptQuestion {
	attemptQuestions := make([]*entity.AttemptQuestion, 0, len(questions))
	for _, question := range questions {
		attemptQuestions = append(attemptQuestions, &entity.AttemptQuestion{
			AttemptQuestionID: uuid.New(),
			AttemptID:         attemptID,
			QuestionID:        question.QuestionID,
			Sequence:          len(attemptQuestions) + 1,
		})
	}

	return attemptQuestions
}

func containsQuestion(questions []*entity.Question, questionID uuid.UUID) bool {
	for _, question := range questions {
		if question.QuestionID == questionID {
			return true
		}
	}

	return false
}

func (s *ExamService) generateExamCode(tx *gorm.DB) (string, error) {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const codeLength = 6

	rand.Seed(time.Now().UnixNano())

	for attempts := 0; attempts < 10; attempts++ {
		code := make([]byte, codeLength)
		for i := range code {
			code[i] = charset[rand.Intn(len(charset))]
		}

		examCode := string(code)

		_, err := s.examRepo.GetExam(tx, model.ExamParam{
			ExamCode: examCode,
		})
		if err == gorm.ErrRecordNotFound {
			return examCode, nil
		}
	}

	return "", apperrors.InternalServer("failed to generate unique exam code")
}
