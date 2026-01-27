package model

import "github.com/google/uuid"

type GetTeam struct {
	TeamID uuid.UUID `json:"-"`
}
type UpdateTeamRequest struct {
	TeamName    string              `json:"team_name" binding:"required"`
	SchoolName  string              `json:"school_name" binding:"required"`
	TeamLeader  LeaderRequest       `json:"leader" binding:"required"`
	TeamMembers []TeamMemberRequest `json:"members" binding:"required"`
}

type LeaderRequest struct {
	Name string `json:"name" binding:"required"`
	NIS  string `json:"nis" binding:"required"`
}

type TeamMemberRequest struct {
	TeamMemberID *uuid.UUID `json:"team_member_id"`
	Name         string     `json:"name"`
	NIS          string     `json:"nis"`
}

type LeaderResponse struct {
	Name string `json:"name"`
	NIS  string `json:"nis"`
}

type UpdateTeamResponse struct {
	TeamID      uuid.UUID         `json:"team_id"`
	TeamName    string            `json:"team_name"`
	School      string            `json:"school_name"`
	TeamLeader  LeaderResponse    `json:"leader"`
	TeamMembers []MembersResponse `json:"members"`
}

type GetAllTeamsResponse struct {
	Teams []TeamListItem `json:"teams"`
}

type TeamListItem struct {
	TeamName   string `json:"team_name"`
	SchoolName string `json:"school_name"`
}
