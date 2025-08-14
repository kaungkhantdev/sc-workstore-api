package controller

import (
	"net/http"
	"strconv"
	"worldstore-api/internal/domain/service"
	"worldstore-api/utils"

	"github.com/gin-gonic/gin"
)

type CountryController struct {
	service *service.CountryService
}

func NewCountryController(service *service.CountryService) *CountryController {
	return &CountryController{service: service}
}

func (handler *CountryController) FindWithPagination(context *gin.Context) {
	page, err := strconv.Atoi(context.DefaultQuery("page", "1"))
	pageSize, err := strconv.Atoi(context.DefaultQuery("page_size", "10"))
	if err != nil {
		utils.ErrorResponse(context, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := handler.service.FindWithPagination(page, pageSize)
	utils.HandleResponse(context, "Success", data, err)
}

func (handler *CountryController) FindById(context *gin.Context) {
	id := context.Param("id")
	intId, err := strconv.Atoi(id)
	if err != nil {
		utils.ErrorResponse(context, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := handler.service.FindById(intId)
	utils.HandleResponse(context, "Success", data, err)

}
