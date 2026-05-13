package service

import (
	"github.com/azmiagr/lms-project/entity"
	"github.com/azmiagr/lms-project/internal/repository"
	"github.com/azmiagr/lms-project/model"
	"github.com/azmiagr/lms-project/pkg/database/mariadb"
	apperrors "github.com/azmiagr/lms-project/pkg/errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ITeamService interface {
	UpdateTeam(userID uuid.UUID, param *model.UpdateTeamRequest) (*model.UpdateTeamResponse, error)
	GetAllTeams() (*model.GetAllTeamsResponse, error)
}

type TeamService struct {
	db                *gorm.DB
	elearningUserRepo repository.IELearningUserRepository
	teamRepo          repository.ITeamRepository
	teamMemberRepo    repository.ITeamMemberRepository
	schoolRepo        repository.ISchoolRepository
}

func NewTeamService(elearningUserRepo repository.IELearningUserRepository, teamRepo repository.ITeamRepository, teamMemberRepo repository.ITeamMemberRepository, schoolRepo repository.ISchoolRepository) ITeamService {
	return &TeamService{
		db:                mariadb.Connection,
		elearningUserRepo: elearningUserRepo,
		teamRepo:          teamRepo,
		teamMemberRepo:    teamMemberRepo,
		schoolRepo:        schoolRepo,
	}
}

func parseFullName(fullName string) (firstName, lastName string) {
	parts := strings.Fields(fullName)
	if len(parts) == 0 {
		return "", ""
	}
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], strings.Join(parts[1:], " ")
}

func (s *TeamService) UpdateTeam(userID uuid.UUID, param *model.UpdateTeamRequest) (*model.UpdateTeamResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	user, err := s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: userID,
	})
	if err != nil {
		return nil, apperrors.Unauthorized("user not found")
	}

	validMembers := []model.TeamMemberRequest{}
	for _, member := range param.TeamMembers {
		if member.Name != "" && member.NIS != "" {
			validMembers = append(validMembers, member)
		}
	}

	if len(validMembers) > 2 {
		return nil, apperrors.BadRequest("max 2 members allowed")
	}

	var schoolID uuid.UUID
	existingSchool, err := s.schoolRepo.GetSchoolByName(tx, param.SchoolName)
	if err == nil {
		schoolID = existingSchool.SchoolID
	} else {
		newSchool := &entity.School{
			SchoolID: uuid.New(),
			Name:     param.SchoolName,
		}
		err = s.schoolRepo.CreateSchool(tx, newSchool)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create school")
		}
		schoolID = newSchool.SchoolID
	}

	firstName, lastName := parseFullName(param.TeamLeader.Name)
	user.FirstName = firstName
	user.LastName = lastName
	user.NIS = param.TeamLeader.NIS
	user.SchoolID = &schoolID
	err = s.elearningUserRepo.UpdateELearningUser(tx, user)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update user")
	}

	user.Team.Name = param.TeamName
	err = s.teamRepo.UpdateTeam(tx, user.Team)
	if err != nil {
		return nil, apperrors.InternalServer("failed to update team")
	}

	existingMembers, _ := s.teamMemberRepo.GetTeamMembersByTeamID(tx, user.Team.TeamID)

	existingMap := make(map[uuid.UUID]*entity.TeamMember)
	for i := range existingMembers {
		existingMap[existingMembers[i].TeamMemberID] = existingMembers[i]
	}

	processedIDs := make(map[uuid.UUID]bool)
	for _, memberReq := range param.TeamMembers {
		if memberReq.Name == "" || memberReq.NIS == "" {
			if memberReq.TeamMemberID != nil {
				_ = s.teamMemberRepo.DeleteTeamMember(tx, *memberReq.TeamMemberID)
			}
			continue
		}
		if memberReq.TeamMemberID != nil {
			if existing, ok := existingMap[*memberReq.TeamMemberID]; ok {
				existing.Name = memberReq.Name
				existing.NIS = memberReq.NIS
				err = s.teamMemberRepo.UpdateTeamMember(tx, existing)
				if err != nil {
					return nil, apperrors.InternalServer("failed to update team member")
				}
				processedIDs[*memberReq.TeamMemberID] = true

				continue
			}
		}
		newMember := &entity.TeamMember{
			TeamMemberID: uuid.New(),
			TeamID:       user.Team.TeamID,
			Name:         memberReq.Name,
			NIS:          memberReq.NIS,
		}
		err = s.teamMemberRepo.CreateTeamMember(tx, newMember)
		if err != nil {
			return nil, apperrors.InternalServer("failed to create team member")
		}
	}

	for id := range existingMap {
		if !processedIDs[id] {
			_ = s.teamMemberRepo.DeleteTeamMember(tx, id)
		}
	}

	updatedUser, err := s.elearningUserRepo.GetELearningUser(tx, model.UserParam{
		ElearningUserID: userID,
	})
	if err != nil {
		return nil, apperrors.Unauthorized("user not found")
	}

	school, err := s.schoolRepo.GetSchool(tx, model.SchoolParam{
		SchoolID: *updatedUser.SchoolID,
	})
	if err != nil {
		return nil, apperrors.Unauthorized("school not found")
	}

	var teamMembers []model.MembersResponse
	for _, member := range updatedUser.Team.TeamMembers {
		teamMembers = append(teamMembers, model.MembersResponse{
			TeamMemberID: member.TeamMemberID,
			Name:         member.Name,
			NIS:          member.NIS,
		})
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.UpdateTeamResponse{
		TeamID:   updatedUser.Team.TeamID,
		TeamName: updatedUser.Team.Name,
		School:   school.Name,
		TeamLeader: model.LeaderResponse{
			Name: updatedUser.FirstName + " " + updatedUser.LastName,
			NIS:  updatedUser.NIS,
		},
		TeamMembers: teamMembers,
	}, nil
}

func (s *TeamService) GetAllTeams() (*model.GetAllTeamsResponse, error) {
	tx := s.db.Begin()
	defer tx.Rollback()

	teams, err := s.teamRepo.GetAllTeams(tx)
	if err != nil {
		return nil, apperrors.InternalServer("failed to fetch teams")
	}

	err = tx.Commit().Error
	if err != nil {
		return nil, apperrors.InternalServer("failed to commit transaction")
	}

	return &model.GetAllTeamsResponse{
		Teams: teams,
	}, nil
}
