package repository

import "gorm.io/gorm"

type Repository struct {
	User              IUserRepository
	ELearningUser     IELearningUserRepository
	Otp               IOtpRepository
	School            ISchoolRepository
	Province          IProvinceRepository
	City              ICityRepository
	Team              ITeamRepository
	TeamMember        ITeamMemberRepository
	Course            ICourseRepository
	Topic             ITopicRepository
	Content           IContentRepository
	Exam              IExamRepository
	ContentBlock      IContentBlockRepository
	Question          IQuestionRepository
	Option            IOptionRepository
	ContentProgress   IContentProgressRepository
	QuizConfiguration IQuizConfigurationRepository
	QuizAttempts      IQuizAttemptsRepository
	QuizAnswer        IQuizAnswerRepository
	ExpHistory        IExpHistoryRepository
	ExamAnswer        IExamAnswerRepository
	Note              INoteRepository
	TabSwitch         ITabSwitchRepository
	UserSession       IUserSessionRepository
	ExamAttempt       IExamAttemptRepository
	Notification      INotificationRepository
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		User:              NewUserRepository(db),
		ELearningUser:     NewELearningUserRepository(db),
		Otp:               NewOtpRepository(db),
		School:            NewSchoolRepository(db),
		Province:          NewProvinceRepository(db),
		City:              NewCityRepository(db),
		Team:              NewTeamRepository(db),
		TeamMember:        NewTeamMemberRepository(db),
		Course:            NewCourseRepository(db),
		Topic:             NewTopicRepository(db),
		Content:           NewContentRepository(db),
		Exam:              NewExamRepository(db),
		ContentBlock:      NewContentBlockRepository(db),
		Question:          NewQuestionRepository(db),
		Option:            NewOptionRepository(db),
		ContentProgress:   NewContentProgressRepository(db),
		QuizConfiguration: NewQuizConfigurationRepository(db),
		QuizAttempts:      NewQuizAttemptsRepository(db),
		QuizAnswer:        NewQuizAnswerRepository(db),
		ExpHistory:        NewExpHistoryRepository(db),
		ExamAnswer:        NewExamAnswerRepository(db),
		Note:              NewNoteRepository(db),
		TabSwitch:         NewTabSwitchRepository(db),
		UserSession:       NewUserSessionRepository(db),
		ExamAttempt:       NewExamAttemptRepository(db),
		Notification:      NewNotificationRepository(db),
	}
}
