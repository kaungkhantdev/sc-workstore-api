package controller

import (
	"net/http"
	"strconv"
	"worldstore-api/internal/domain/service"
	"worldstore-api/utils"

	"github.com/gin-gonic/gin"
)

type StorageTypeController struct {
	service *service.StorageTypeService
}

func NewStorageTypeController(service *service.StorageTypeService) *StorageTypeController {
	return &StorageTypeController{service: service}
}

func (handler *StorageTypeController) FindWithPagination(ctx *gin.Context) {
	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
	}

	data, err := handler.service.FindWithPagination(page, pageSize)
	utils.HandleResponse(ctx, "Success", data, err)

}

func (handler *StorageTypeController) FindById(ctx *gin.Context) {
	id := ctx.Param("id")
	intId, err := strconv.Atoi(id)
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
	}

	data, err := handler.service.FindById(intId)
	utils.HandleResponse(ctx, "Success", data, err)
}
