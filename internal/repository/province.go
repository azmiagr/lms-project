package repository

import (
	"github.com/azmiagr/lms-project/entity"

	"gorm.io/gorm"
)

type IProvinceRepository interface {
	GetAllProvince(tx *gorm.DB) ([]*entity.Province, error)
}

type ProvinceRepository struct {
	db *gorm.DB
}

func NewProvinceRepository(db *gorm.DB) IProvinceRepository {
	return &ProvinceRepository{db: db}
}

func (r *ProvinceRepository) GetAllProvince(tx *gorm.DB) ([]*entity.Province, error) {
	var pronvinces []*entity.Province
	err := r.db.Find(&pronvinces).Error
	if err != nil {
		return nil, err
	}

	return pronvinces, nil
}
