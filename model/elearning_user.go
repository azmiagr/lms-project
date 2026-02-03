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
	NIS          string    `json:"nis,omitempty"`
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
	School          string    `json:"school"`
}

type BulkParticipantResponse struct {
	Success []*AddParticipantResponse `json:"success"`
	Skipped []SkippedParticipant      `json:"skipped"`
	Summary BulkSummary               `json:"summary"`
}

type SkippedParticipant struct {
	RowNumber  int    `json:"row_number"`
	TeamName   string `json:"team_name"`
	LeaderName string `json:"leader_name,omitempty"`
	School     string `json:"school,omitempty"`
	Reason     string `json:"reason"`
}

type BulkSummary struct {
	TotalRows    int `json:"total_rows"`
	SuccessCount int `json:"success_count"`
	SkippedCount int `json:"skipped_count"`
}

type GetMyProfileResponse struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	TotalExp int    `json:"total_exp"`
}

type GetAllElearningUserResponse struct {
	ElearningUserID uuid.UUID         `json:"elearning_user_id"`
	Username        string            `json:"username"`
	Password        string            `json:"password,omitempty"`
	TeamName        string            `json:"team_name"`
	LeaderName      string            `json:"leader_name"`
	School          string            `json:"school"`
	TeamMembers     []MembersResponse `json:"team_members"`
}
