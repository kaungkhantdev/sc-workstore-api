package controller

import (
	"net/http"
	"strconv"
	"worldstore-api/internal/domain/service"
	"worldstore-api/utils"

	"github.com/gin-gonic/gin"
)

type StoreController struct {
	service *service.StoreService
}

func NewStoreController(service *service.StoreService) *StoreController {
	return &StoreController{service: service}
}

func (handler *StoreController) FindWithPagination(ctx *gin.Context) {
	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
	}

	data, err := handler.service.FindWithPagination(page, pageSize)
	utils.HandleResponse(ctx, "Success", data, err)

}

func (handler *StoreController) FindById(ctx *gin.Context) {
	id := ctx.Param("id")
	intId, err := strconv.Atoi(id)
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := handler.service.FindById(intId)
	utils.HandleResponse(ctx, "Success", data, err)
}

func (handler *StoreController) FindBySlug(ctx *gin.Context) {
	slug := ctx.Param("slug")

	data, err := handler.service.FindBySlug(slug)
	utils.HandleResponse(ctx, "Success", data, err)
}
