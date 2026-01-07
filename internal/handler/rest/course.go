package rest

import (
	"net/http"
	"stuudi/entity"
	"stuudi/model"
	"stuudi/pkg/response"
	"stuudi/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (r *Rest) CreateCourse(c *gin.Context) {
	var userID uuid.UUID
	elearningUser, exists := c.Get("elearning_user")
	if exists {
		if u, ok := elearningUser.(*entity.ELearningUser); ok {
			userID = u.ElearningUserID
		}
	}

	var param model.CreateCourseRequest

	param.Name = c.PostForm("name")
	param.Description = c.PostForm("description")

	if param.Name == "" || param.Description == "" {
		response.Error(c, http.StatusBadRequest, "invalid request", nil)
		return
	}

	file, err := c.FormFile("photo")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}

	err = validator.ValidateImageFile(file, 1)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}

	result, err := r.service.Course.CreateCourse(userID, &param, file)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "course created successfully", result)
}
