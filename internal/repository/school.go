package repository

import (
	"stuudi/entity"

	"gorm.io/gorm"
)

type ISchoolRepository interface {
	CreateSchool(tx *gorm.DB, school *entity.School) error
	GetSchoolByName(tx *gorm.DB, name string) (*entity.School, error)
}

type SchoolRepository struct {
	db *gorm.DB
}

func NewSchoolRepository(db *gorm.DB) ISchoolRepository {
	return &SchoolRepository{db: db}
}

func (r *SchoolRepository) CreateSchool(tx *gorm.DB, school *entity.School) error {
	err := tx.Create(school).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *SchoolRepository) GetSchoolByName(tx *gorm.DB, name string) (*entity.School, error) {
	var school entity.School
	err := tx.Where("name = ?", name).First(&school).Error
	if err != nil {
		return nil, err
	}

	return &school, nil
}
