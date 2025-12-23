package rest

import (
	"net/http"
	"stuudi/pkg/response"

	"github.com/gin-gonic/gin"
)

func (r *Rest) GetAllProvince(c *gin.Context) {
	province, err := r.service.Province.GetAllProvince()
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get all province", province)
}
