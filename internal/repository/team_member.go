package repository

import (
	"github.com/azmiagr/lms-project/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ITeamMemberRepository interface {
	CreateTeamMember(tx *gorm.DB, member *entity.TeamMember) error
	UpdateTeamMember(tx *gorm.DB, member *entity.TeamMember) error
	DeleteTeamMember(tx *gorm.DB, teamMemberID uuid.UUID) error
	GetTeamMembersByTeamID(tx *gorm.DB, teamID uuid.UUID) ([]*entity.TeamMember, error)
}

type TeamMemberRepository struct {
	db *gorm.DB
}

func NewTeamMemberRepository(db *gorm.DB) ITeamMemberRepository {
	return &TeamMemberRepository{db: db}
}

func (r *TeamMemberRepository) CreateTeamMember(tx *gorm.DB, member *entity.TeamMember) error {
	err := tx.Create(member).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *TeamMemberRepository) UpdateTeamMember(tx *gorm.DB, member *entity.TeamMember) error {
	err := tx.Save(member).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *TeamMemberRepository) DeleteTeamMember(tx *gorm.DB, teamMemberID uuid.UUID) error {
	err := tx.Where("team_member_id = ?", teamMemberID).
		Delete(&entity.TeamMember{}).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *TeamMemberRepository) GetTeamMembersByTeamID(tx *gorm.DB, teamID uuid.UUID) ([]*entity.TeamMember, error) {
	var members []*entity.TeamMember
	err := tx.Where("team_id = ?", teamID).
		Find(&members).Error
	if err != nil {
		return nil, err
	}
	return members, nil
}
