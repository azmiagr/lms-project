package service

import (
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/pkg/bcrypt"
	"github.com/azmiagr/lms-project/pkg/jwt"
	"github.com/azmiagr/lms-project/pkg/supabase"
)

type Service struct {
	User          IUserService
	ELearningUser IELearningUserService
	Province      IProvinceService
	City          ICityService
	Team          ITeamService
	Course        ICourseService
	Topic         ITopicService
	Content       IContentService
	Quiz          IQuizService
	Exam          IExamService
	Note          INoteService
	School        ISchoolService
	Notification  INotificationService
}

func NewService(repo *repository.Repository, bcrypt bcrypt.Interface, jwt jwt.Interface, supabase supabase.Interface) *Service {
	elearningUserService := NewELearningUserService(repo.ELearningUser, repo.Otp, bcrypt, jwt, repo.School, repo.Team, repo.ExpHistory, repo.Course, repo.TeamMember, repo.UserSession)
	notificationService := NewNotificationService(repo.Notification, repo.Course)
	return &Service{
		User:          NewUserService(repo.User, repo.Otp, bcrypt, jwt),
		ELearningUser: elearningUserService,
		Province:      NewProvinceService(repo.Province),
		City:          NewCityService(repo.City),
		Team:          NewTeamService(repo.ELearningUser, repo.Team, repo.TeamMember, repo.School),
		Course:        NewCourseService(repo.Course, supabase, repo.Topic, repo.Content, repo.Exam, repo.ELearningUser, repo.Note),
		Topic:         NewTopicService(repo.Topic, repo.Course, repo.ContentProgress, repo.ContentBlock, notificationService),
		Content:       NewContentService(repo.Content, repo.ContentBlock, repo.Course, repo.Topic, supabase, repo.Question, repo.Option, repo.ContentProgress, elearningUserService, repo.ELearningUser, repo.QuizConfiguration, notificationService),
		Quiz:          NewQuizService(repo.QuizConfiguration, repo.Content, repo.Topic, repo.Course, repo.Question, repo.Option, repo.ContentBlock, repo.QuizAttempts, repo.ELearningUser, repo.QuizAnswer, repo.ContentProgress, elearningUserService, repo.Exam, supabase),
		Exam:          NewExamService(repo.Exam, repo.Course, repo.Question, repo.Option, repo.ELearningUser, repo.Topic, repo.ContentProgress, repo.Content, repo.ExamAnswer, repo.School, repo.TabSwitch, repo.ExamAttempt, supabase),
		Note:          NewNoteService(repo.Note, repo.Topic, repo.Course),
		School:        NewSchoolService(repo.School),
		Notification:  notificationService,
	}
}
