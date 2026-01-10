package rest

import (
	"fmt"
	"os"
	"stuudi/internal/service"
	"stuudi/pkg/middleware"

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
	baseURL := r.router.Group("/api/v1")

	province := baseURL.Group("/province")
	province.GET("/all", r.GetAllProvince)

	city := baseURL.Group("/city")
	city.GET("/all", r.GetAllCity)
	city.GET("/:province_id", r.GetCityByProvinceID)

	auth := baseURL.Group("/auth")
	auth.POST("/register-user/otp", r.RegisterSendOTP)
	auth.POST("/register-user/verify-otp", r.RegisterVerifyOTP)
	auth.POST("/register-user/complete", r.RegisterComplete)
	auth.POST("/register-elearning/otp", r.RegisterElearningSendOTP)
	auth.POST("/register-elearning/verify-otp", r.RegisterElearningVerifyOTP)
	auth.POST("/register-elearning/complete", r.RegisterElearningUserComplete)
	auth.POST("/login-elearning", r.Login)

	elearning := baseURL.Group("/elearning")
	elearning.Use(r.middleware.AuthenticateELearningUser)
	elearning.GET("/team-details", r.GetTeamDetails)
	elearning.PUT("/update-team", r.UpdateTeam)

	teacher := baseURL.Group("/teacher")
	teacher.Use(r.middleware.AuthenticateELearningUser, r.middleware.OnlyTeacher)
	teacher.GET("/courses", r.GetMyTeachingCourses)
	teacher.GET("/courses/:courseID/students", r.GetEnrolledStudents)
	teacher.POST("/add-course", r.CreateCourse)
	teacher.POST("/courses/:courseID/add-teacher", r.AddCoTeacher)
	teacher.PATCH("/courses/:courseID", r.UpdateCourse)
	teacher.DELETE("/courses/:courseID", r.DeleteCourse)

	student := baseURL.Group("/student")
	student.Use(r.middleware.AuthenticateELearningUser)
	student.GET("/courses", r.GetMyEnrolledCourses)
	student.GET("/courses/:course_id", r.GetCourseDetails)
	student.POST("/enroll", r.EnrollCourse)

	course := baseURL.Group("/courses")
	course.GET("/browse", r.middleware.OptionalAuthenticateELearningUser, r.BrowseCourses)
}

func (r *Rest) Run() {
	addr := os.Getenv("ADDRESS")
	port := os.Getenv("PORT")

	r.router.Run(fmt.Sprintf("%s:%s", addr, port))
}
