package service

import (
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"

	"gorm.io/gorm"
)

type IProvinceService interface {
	GetAllProvince() ([]*model.GetAllProvinceResponse, error)
}

type ProvinceService struct {
	db           *gorm.DB
	provinceRepo repository.IProvinceRepository
}

func NewProvinceService(provinceRepo repository.IProvinceRepository) IProvinceService {
	return &ProvinceService{
		db:           mariadb.Connection,
		provinceRepo: provinceRepo,
	}
}

func (s *ProvinceService) GetAllProvince() ([]*model.GetAllProvinceResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	provinces, err := s.provinceRepo.GetAllProvince(tx)
	if err != nil {
		return nil, err
	}

	var provinceResponses []*model.GetAllProvinceResponse
	for _, province := range provinces {
		provinceResponses = append(provinceResponses, &model.GetAllProvinceResponse{
			ProvinceID:   province.ProvinceID,
			ProvinceName: province.Name,
		})
	}

	return provinceResponses, nil
}
