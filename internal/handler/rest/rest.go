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

	auth := baseURL.Group("/auth")
	auth.POST("/register-user/otp", r.RegisterSendOTP)
	auth.POST("/register-user/verify-otp", r.RegisterVerifyOTP)
	auth.POST("/register-user/complete", r.RegisterComplete)

}

func (r *Rest) Run() {
	addr := os.Getenv("ADDRESS")
	port := os.Getenv("PORT")

	r.router.Run(fmt.Sprintf("%s:%s", addr, port))
}
