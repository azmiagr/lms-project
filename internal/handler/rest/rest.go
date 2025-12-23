package rest

import (
	"fmt"
	"os"
	"stuudi/internal/service"

	"github.com/gin-gonic/gin"
)

type Rest struct {
	router  *gin.Engine
	service *service.Service
}

func NewRest(service *service.Service) *Rest {
	return &Rest{
		router:  gin.Default(),
		service: service,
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

}

func (r *Rest) Run() {
	addr := os.Getenv("ADDRESS")
	port := os.Getenv("PORT")

	r.router.Run(fmt.Sprintf("%s:%s", addr, port))
}
