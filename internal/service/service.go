package service

import (
	"stuudi/internal/repository"
	"stuudi/pkg/bcrypt"
	"stuudi/pkg/jwt"
)

type Service struct {
	User          IUserService
	ELearningUser IELearningUserService
}

func NewService(repo *repository.Repository, bcrypt bcrypt.Interface, jwt jwt.Interface) *Service {
	return &Service{
		User:          NewUserService(repo.User, repo.Otp, bcrypt, jwt),
		ELearningUser: NewELearningUserService(repo.ELearningUser, bcrypt, jwt),
	}
}
