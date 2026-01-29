package rest

import (
	"net/http"
	"stuudi/pkg/response"

	"github.com/gin-gonic/gin"
)

func (r *Rest) SearchSchool(c *gin.Context) {
	name := c.Query("name")
	schools, err := r.service.School.SearchSchool(name)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get schools", schools)

}
