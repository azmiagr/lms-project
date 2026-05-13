package repository

import (
	"github.com/azmiagr/lms-project/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ICityRepository interface {
	GetAllCity(tx *gorm.DB) ([]*entity.City, error)
	GetCityByProvinceID(tx *gorm.DB, provinceID uuid.UUID) ([]*entity.City, error)
}

type CityRepository struct {
	db *gorm.DB
}

func NewCityRepository(db *gorm.DB) ICityRepository {
	return &CityRepository{db: db}
}

func (r *CityRepository) GetAllCity(tx *gorm.DB) ([]*entity.City, error) {
	var cities []*entity.City
	err := r.db.Find(&cities).Error
	if err != nil {
		return nil, err
	}

	return cities, nil
}

func (r *CityRepository) GetCityByProvinceID(tx *gorm.DB, provinceID uuid.UUID) ([]*entity.City, error) {
	var cities []*entity.City
	err := r.db.Where("province_id = ?", provinceID).Find(&cities).Error
	if err != nil {
		return nil, err
	}

	return cities, nil
}
