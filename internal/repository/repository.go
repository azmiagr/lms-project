package repository

import "gorm.io/gorm"

type Repository struct {
	User          IUserRepository
	ELearningUser IELearningUserRepository
	Otp           IOtpRepository
	School        ISchoolRepository
	Province      IProvinceRepository
	City          ICityRepository
	Team          ITeamRepository
	TeamMember    ITeamMemberRepository
	Course        ICourseRepository
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		User:          NewUserRepository(db),
		ELearningUser: NewELearningUserRepository(db),
		Otp:           NewOtpRepository(db),
		School:        NewSchoolRepository(db),
		Province:      NewProvinceRepository(db),
		City:          NewCityRepository(db),
		Team:          NewTeamRepository(db),
		TeamMember:    NewTeamMemberRepository(db),
		Course:        NewCourseRepository(db),
	}
}
