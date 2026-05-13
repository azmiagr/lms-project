package rest

import (
	"fmt"
	"github.com/azmiagr/lms-project/internal/service"
	"github.com/azmiagr/lms-project/pkg/middleware"
	"os"

	"github.com/gin-gonic/gin"
)

type Rest struct {
	router     *gin.Engine
	service    *service.Service
	middleware middleware.Interface
}

func NewRest(service *service.Service, middleware middleware.Interface) *Rest {
	return &Rest{
		router:     gin.Default(),
		service:    service,
		middleware: middleware,
	}
}

func (r *Rest) MountEndpoint() {
	r.router.Use(r.middleware.Cors())
	baseURL := r.router.Group("/api/v1")
	baseURL.GET("/upcoming-exam", r.GetUpcomingExam)
	baseURL.GET("/search/school", r.SearchSchool)

	province := baseURL.Group("/province")
	province.GET("/all", r.GetAllProvince)

	city := baseURL.Group("/city")
	city.GET("/all", r.GetAllCity)
	city.GET("/:province_id", r.GetCityByProvinceID)

	teams := baseURL.Group("/teams")
	teams.GET("", r.GetAllTeams)

	auth := baseURL.Group("/auth")
	auth.POST("/register-user/otp", r.RegisterSendOTP)
	auth.POST("/register-user/verify-otp", r.RegisterVerifyOTP)
	auth.POST("/register-user/complete", r.RegisterComplete)
	auth.POST("/register-elearning/otp", r.RegisterElearningSendOTP)
	auth.POST("/register-elearning/verify-otp", r.RegisterElearningVerifyOTP)
	auth.POST("/register-elearning/complete", r.RegisterElearningUserComplete)
	auth.POST("/login-elearning", r.Login)
	auth.POST("/logout-elearning", r.Logout)

	elearning := baseURL.Group("/elearning")
	elearning.Use(r.middleware.AuthenticateELearningUser)
	elearning.GET("/team-details", r.GetTeamDetails)
	elearning.PUT("/update-team", r.UpdateTeam)

	teacher := baseURL.Group("/teacher")
	teacher.Use(r.middleware.AuthenticateELearningUser, r.middleware.OnlyTeacher)
	teacher.GET("/search/student", r.GetElearningUserByName)
	teacher.GET("/courses", r.GetMyTeachingCourses)
	teacher.GET("/courses/:courseID/students", r.GetEnrolledStudents)
	teacher.GET("/content/:contentID/quiz/configure", r.GetQuizConfiguration)
	teacher.GET("/content/:contentID/quiz/results", r.GetQuizResults)
	teacher.GET("/content/:contentID/quiz/details", r.GetQuizDetails)
	teacher.GET("/exams/:examID/results", r.ViewExamResults)
	teacher.GET("/exams/:examID/dashboard", r.GetExamDashboard)
	teacher.GET("/participants/template", r.DownloadParticipantTemplate)
	teacher.GET("/content/:contentID", r.GetContentDetailsForTeacher)
	teacher.GET("/course/:courseID/exams", r.GetCourseExam)
	teacher.GET("/exam/:examID/details", r.GetExamDetailsForTeacher)
	teacher.GET("/exams", r.GetAllExams)
	teacher.GET("/participants", r.GetAllElearningUser)
	teacher.GET("/exams/:examID/disqualified", r.GetDisqualifiedParticipants)
	teacher.GET("/exams/:examID/cheating", r.GetCheatingReport)
	teacher.GET("/exams/:examID/participants", r.GetExamParticipants)
	teacher.POST("/course/:courseID/enroll", r.EnrollUserToCourse)
	teacher.POST("/content/:contentID/quiz", r.AddQuestionToQuiz)
	teacher.POST("/content/:contentID/quiz/configure", r.ConfigureQuiz)
	teacher.POST("/add-course", r.CreateCourse)
	teacher.POST("/courses/:courseID/add-teacher", r.AddCoTeacher)
	teacher.POST("/courses/:courseID/topics", r.CreateTopic)
	teacher.POST("/topics/:topicID/content", r.CreateContent)
	teacher.POST("/content/:contentID/blocks/text", r.AddTextBlock)
	teacher.POST("/content/:contentID/blocks/media", r.AddMediaBlock)
	teacher.POST("/content/:contentID/blocks/quiz", r.AddQuizBlock)
	teacher.POST("/blocks/:blockID/questions", r.AddQuestionToQuizBlock)
	teacher.POST("/courses/:courseID/exam", r.CreateExam)
	teacher.POST("/exams/:examID/questions", r.AddQuestionToExam)
	teacher.POST("/add-participant", r.AddParticipant)
	teacher.POST("/add-participant/bulk", r.AddParticipantsBulk)
	teacher.PATCH("/topics/:topicID", r.UpdateTopic)
	teacher.PATCH("/courses/:courseID/topics/reorder", r.ReorderTopics)
	teacher.PATCH("/content/:contentID", r.UpdateContent)
	teacher.PATCH("/content/:contentID/blocks/reorder", r.ReorderBlocks)
	teacher.PATCH("/topics/:topicID/contents/reorder", r.ReorderContents)
	teacher.PATCH("/courses/:courseID", r.UpdateCourse)
	teacher.PATCH("/blocks/text/:blockID", r.UpdateTextBlock)
	teacher.PATCH("/blocks/media/:blockID", r.UpdateMediaBlock)
	teacher.PATCH("/blocks/quiz/:blockID", r.UpdateQuizBlock)
	teacher.PATCH("/questions/:questionID", r.UpdateQuestion)
	teacher.PATCH("/exams/:examID", r.UpdateExam)
	teacher.DELETE("/questions/:questionID", r.DeleteQuestion)
	teacher.DELETE("/blocks/:blockID", r.DeleteBlock)
	teacher.DELETE("/content/:contentID", r.DeleteContent)
	teacher.DELETE("/topics/:topicID", r.DeleteTopic)
	teacher.DELETE("/courses/:courseID", r.DeleteCourse)
	teacher.DELETE("/exams/:examID", r.DeleteExam)
	teacher.DELETE("/course/:courseID/unenroll", r.UnenrollUserFromCourse)
	teacher.DELETE("/elearning-user/:userID", r.DeleteELearningUser)

	student := baseURL.Group("/student")
	student.Use(r.middleware.AuthenticateELearningUser)
	student.GET("/profile", r.GetMyProfile)
	student.GET("/courses", r.GetMyEnrolledCourses)
	student.GET("/courses/:courseID", r.GetCourseDetails)
	student.GET("/courses/:courseID/topics", r.GetCourseTopics)
	student.GET("/content/:contentID", r.GetContentDetails)
	student.GET("/quiz-attempts/:attemptID/result", r.ViewQuizResult)
	student.GET("/quiz-attempts", r.GetMyQuizAttempts)
	student.GET("/exams/:examID/resume", r.ResumeExam)
	student.GET("/exams-attempt/:attemptID/result", r.ViewExamResult)
	student.GET("/exams-attempts", r.GetMyExamAttempts)
	student.GET("/content/:contentID/quiz/resume", r.ResumeQuiz)
	student.GET("/notifications", r.GetMyNotifications)
	student.GET("/notifications/unread-count", r.GetUnreadCount)
	student.PATCH("/notifications/:notificationID/read", r.MarkNotificationAsRead)
	student.PATCH("/notifications/read-all", r.MarkAllNotificationsAsRead)
	student.POST("/enroll", r.EnrollCourse)
	student.POST("/content/:contentID/complete", r.MarkContentComplete)
	student.POST("/content/:contentID/incomplete", r.MarkContentIncomplete)
	student.POST("/content/:contentID/quiz/start", r.StartQuiz)
	student.POST("/content/quiz/check-answer", r.CheckQuizAnswer)
	student.POST("/quiz-attempts/:attemptID/answers", r.SubmitAnswer)
	student.POST("/quiz-attempts/:attemptID/submit", r.SubmitQuiz)
	student.POST("/exams/access", r.AccessExam)
	student.POST("/exams/:examID/start", r.StartExamAttempt)
	student.POST("/exams-attempt/:attemptID/answers", r.SubmitExamAnswer)
	student.POST("/exams-attempt/:attemptID/submit", r.SubmitExamFinal)
	student.POST("/exams-attempt/:attemptID/tab-switch", r.RecordTabSwitch)
	student.GET("/topics/:topicID/notes", r.GetTopicNotes)
	student.POST("/topics/:topicID/notes", r.CreateNote)
	student.PATCH("/notes/:noteID", r.UpdateNote)
	student.DELETE("/notes/:noteID", r.DeleteNote)
	student.DELETE("/courses/:courseID/unenroll", r.UnenrollMe)
	student.DELETE("/quiz-attempts/:attemptID/questions/:questionID", r.ClearAnswer)
	student.DELETE("/exams-attempt/:attemptID/questions/:questionID", r.ClearAnswerExam)
	student.DELETE("/notifications", r.DeleteAllNotification)
	student.DELETE("/notifications/:notificationID", r.DeleteNotification)

	course := baseURL.Group("/courses")
	course.GET("/browse", r.middleware.OptionalAuthenticateELearningUser, r.BrowseCourses)
}

func (r *Rest) Run() {
	addr := os.Getenv("ADDRESS")
	port := os.Getenv("PORT")

	r.router.Run(fmt.Sprintf("%s:%s", addr, port))
}
