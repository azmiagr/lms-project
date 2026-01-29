package model

import "github.com/google/uuid"

type GetTeamDetails struct {
	TeamID     uuid.UUID         `json:"team_id"`
	TeamName   string            `json:"team_name"`
	School     string            `json:"school"`
	TeamLeader string            `json:"team_leader"`
	NIS        string            `json:"nis"`
	TeamMember []MembersResponse `json:"team_member"`
}

type MembersResponse struct {
	TeamMemberID uuid.UUID `json:"team_member_id"`
	Name         string    `json:"name"`
	NIS          string    `json:"nis"`
}

type GetElearningUserByName struct {
	ElearningUserID uuid.UUID `json:"elearning_user_id"`
	Name            string    `json:"name"`
}

type EnrollUserToCourseParam struct {
	ElearningUserID uuid.UUID `json:"elearning_user_id" binding:"required"`
}
