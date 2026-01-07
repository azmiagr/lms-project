package repository

import (
	"stuudi/entity"
	"stuudi/model"

	"gorm.io/gorm"
)

type ITeamRepository interface {
	CreateTeam(tx *gorm.DB, team *entity.Team) error
	GetTeam(tx *gorm.DB, param model.GetTeam) (*entity.Team, error)
	UpdateTeam(tx *gorm.DB, team *entity.Team) error
}

type TeamRepository struct {
	db *gorm.DB
}

func NewTeamRepository(db *gorm.DB) ITeamRepository {
	return &TeamRepository{db: db}
}

func (r *TeamRepository) CreateTeam(tx *gorm.DB, team *entity.Team) error {
	err := tx.Create(team).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *TeamRepository) GetTeam(tx *gorm.DB, param model.GetTeam) (*entity.Team, error) {
	var team entity.Team
	err := tx.Preload("TeamMembers").Where(&param).First(&team).Error
	if err != nil {
		return nil, err
	}
	return &team, nil
}

func (r *TeamRepository) UpdateTeam(tx *gorm.DB, team *entity.Team) error {
	err := tx.Save(team).Error
	if err != nil {
		return err
	}
	return nil
}
