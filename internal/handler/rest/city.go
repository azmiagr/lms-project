package rest

import (
	"net/http"
	"stuudi/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (r *Rest) GetAllCity(c *gin.Context) {
	city, err := r.service.City.GetAllCity()
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get all city", city)
}

func (r *Rest) GetCityByProvinceID(c *gin.Context) {
	provinceIDStr := c.Param("province_id")
	provinceID, err := uuid.Parse(provinceIDStr)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid province id", err)
		return
	}

	city, err := r.service.City.GetCityByProvinceID(provinceID)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "success to get city by province id", city)
}
