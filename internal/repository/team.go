package repository

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/model"

	"gorm.io/gorm"
)

type ITeamRepository interface {
	CreateTeam(tx *gorm.DB, team *entity.Team) error
	GetTeam(tx *gorm.DB, param model.GetTeam) (*entity.Team, error)
	GetTeamByName(tx *gorm.DB, teamName string) (*entity.Team, error)
	UpdateTeam(tx *gorm.DB, team *entity.Team) error
	GetAllTeams(tx *gorm.DB) ([]model.TeamListItem, error)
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

func (r *TeamRepository) GetTeamByName(tx *gorm.DB, teamName string) (*entity.Team, error) {
	var team entity.Team
	err := tx.Where("name = ?", teamName).First(&team).Error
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

func (r *TeamRepository) GetAllTeams(tx *gorm.DB) ([]model.TeamListItem, error) {
	var teams []model.TeamListItem
	err := tx.Table("teams").
		Select("teams.name as team_name, COALESCE(schools.name, '') as school_name").
		Joins("JOIN e_learning_users ON e_learning_users.elearning_user_id = teams.elearning_user_id").
		Joins("LEFT JOIN schools ON schools.school_id = e_learning_users.school_id").
		Scan(&teams).Error

	if err != nil {
		return nil, err
	}

	return teams, nil
}
