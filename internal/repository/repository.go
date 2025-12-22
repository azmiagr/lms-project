package repository

import "gorm.io/gorm"

type Repository struct {
	User          IUserRepository
	ELearningUser IELearningUserRepository
	Otp           IOtpRepository
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		User:          NewUserRepository(db),
		ELearningUser: NewELearningUserRepository(db),
		Otp:           NewOtpRepository(db),
	}
}
