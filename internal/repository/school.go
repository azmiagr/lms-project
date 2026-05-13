package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"

	"gorm.io/gorm"
)

type ISchoolRepository interface {
	CreateSchool(tx *gorm.DB, school *entity.School) error
	GetSchoolByName(tx *gorm.DB, name string) (*entity.School, error)
	GetSchool(tx *gorm.DB, param model.SchoolParam) (*entity.School, error)
	SearchSchool(tx *gorm.DB, name string) ([]*entity.School, error)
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

func (r *SchoolRepository) GetSchool(tx *gorm.DB, param model.SchoolParam) (*entity.School, error) {
	var school entity.School
	err := tx.Where(&param).First(&school).Error
	if err != nil {
		return nil, err
	}

	return &school, nil
}

func (r *SchoolRepository) SearchSchool(tx *gorm.DB, name string) ([]*entity.School, error) {
	var schools []*entity.School
	err := tx.Where("name LIKE ?", "%"+name+"%").Find(&schools).Error
	if err != nil {
		return nil, err
	}

	return schools, nil
}
