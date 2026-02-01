package middleware

import (
	"stuudi/internal/repository"
	"stuudi/internal/service"
	"stuudi/pkg/jwt"

	"github.com/gin-gonic/gin"
)

type Interface interface {
	AuthenticateUser(c *gin.Context)
	AuthenticateELearningUser(c *gin.Context)
	OptionalAuthenticateUser(c *gin.Context)
	OptionalAuthenticateELearningUser(c *gin.Context)
	Cors() gin.HandlerFunc
	OnlyAdmin(c *gin.Context)
	OnlyTeacher(c *gin.Context)
}

type middleware struct {
	service *service.Service
	jwtAuth jwt.Interface
	repo    *repository.Repository
}

func Init(service *service.Service, jwtAuth jwt.Interface, repo *repository.Repository) Interface {
	return &middleware{
		service: service,
		jwtAuth: jwtAuth,
		repo:    repo,
	}
}
