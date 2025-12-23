package service

import (
	"stuudi/internal/repository"
	"stuudi/pkg/bcrypt"
	"stuudi/pkg/jwt"
)

type Service struct {
	User          IUserService
	ELearningUser IELearningUserService
	Province      IProvinceService
	City          ICityService
}

func NewService(repo *repository.Repository, bcrypt bcrypt.Interface, jwt jwt.Interface) *Service {
	return &Service{
		User:          NewUserService(repo.User, repo.Otp, bcrypt, jwt),
		ELearningUser: NewELearningUserService(repo.ELearningUser, repo.Otp, bcrypt, jwt, repo.School),
		Province:      NewProvinceService(repo.Province),
		City:          NewCityService(repo.City),
	}
}
