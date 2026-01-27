package rest

import (
	"net/http"
	"stuudi/entity"
	"stuudi/model"
	"stuudi/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (r *Rest) UpdateTeam(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	var param model.UpdateTeamRequest
	err := c.ShouldBindJSON(&param)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "failed to bind input", err)
		return
	}

	result, err := r.service.Team.UpdateTeam(userID, &param)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "team updated successfully", result)

}

func (r *Rest) GetAllTeams(c *gin.Context) {
	result, err := r.service.Team.GetAllTeams()
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "teams retrieved successfully", result)
}
