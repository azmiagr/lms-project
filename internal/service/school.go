package service

import (
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"

	"gorm.io/gorm"
)

type ISchoolService interface {
	SearchSchool(name string) ([]*model.SearchSchoolResponse, error)
}

type SchoolService struct {
	db         *gorm.DB
	schoolRepo repository.ISchoolRepository
}

func NewSchoolService(schoolRepo repository.ISchoolRepository) ISchoolService {
	return &SchoolService{
		db:         mariadb.Connection,
		schoolRepo: schoolRepo,
	}
}

func (s *SchoolService) SearchSchool(name string) ([]*model.SearchSchoolResponse, error) {
	var schoolsResponse []*model.SearchSchoolResponse

	tx := s.db.Begin()
	defer tx.Rollback()

	schools, err := s.schoolRepo.SearchSchool(tx, name)
	if err != nil {
		return nil, err
	}

	for _, school := range schools {
		schoolsResponse = append(schoolsResponse, &model.SearchSchoolResponse{
			SchoolID: school.SchoolID,
			Name:     school.Name,
		})
	}

	return schoolsResponse, nil
}
