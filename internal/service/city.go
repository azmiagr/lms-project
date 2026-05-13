package service

import (
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ICityService interface {
	GetAllCity() ([]*model.GetCityResponse, error)
	GetCityByProvinceID(provinceID uuid.UUID) ([]*model.GetCityResponse, error)
}

type CityService struct {
	db       *gorm.DB
	cityRepo repository.ICityRepository
}

func NewCityService(cityRepo repository.ICityRepository) ICityService {
	return &CityService{
		db:       mariadb.Connection,
		cityRepo: cityRepo,
	}
}

func (s *CityService) GetAllCity() ([]*model.GetCityResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	cities, err := s.cityRepo.GetAllCity(tx)
	if err != nil {
		return nil, err
	}

	var cityResponses []*model.GetCityResponse
	for _, city := range cities {
		cityResponses = append(cityResponses, &model.GetCityResponse{
			CityID:   city.CityID,
			CityName: city.Name,
		})
	}

	return cityResponses, nil
}

func (s *CityService) GetCityByProvinceID(provinceID uuid.UUID) ([]*model.GetCityResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	cities, err := s.cityRepo.GetCityByProvinceID(tx, provinceID)
	if err != nil {
		return nil, err
	}

	var cityResponses []*model.GetCityResponse
	for _, city := range cities {
		cityResponses = append(cityResponses, &model.GetCityResponse{
			CityID:   city.CityID,
			CityName: city.Name,
		})
	}

	return cityResponses, nil
}
