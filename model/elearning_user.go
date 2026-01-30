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

type AddParticipantRequest struct {
	LeaderName string                 `json:"leader_name" binding:"required"`
	TeamName   string                 `json:"team_name" binding:"required"`
	School     string                 `json:"school" binding:"required"`
	Members    []AddTeamMemberRequest `json:"members" binding:"required,min=1,max=2"`
}

type AddTeamMemberRequest struct {
	Name string `json:"name" binding:"required"`
}

type AddParticipantResponse struct {
	ElearningUserID uuid.UUID `json:"elearning_user_id"`
	Username        string    `json:"username"`
	Password        string    `json:"password"`
	TeamName        string    `json:"team_name"`
}

type GetMyProfileResponse struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	TotalExp int    `json:"total_exp"`
}
