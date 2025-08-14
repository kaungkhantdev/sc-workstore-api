package controller

import (
	"net/http"
	"strconv"
	"worldstore-api/internal/domain/service"
	"worldstore-api/utils"

	"github.com/gin-gonic/gin"
)

type StorageUnitController struct {
	service *service.StorageUnitService
}

func NewStorageUnitController(service *service.StorageUnitService) *StorageUnitController {
	return &StorageUnitController{service: service}
}

func (handler *StorageUnitController) FindWithPagination(ctx *gin.Context) {
	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
	}

	data, err := handler.service.FindWithPagination(page, pageSize)
	utils.HandleResponse(ctx, "Success", data, err)

}

func (handler *StorageUnitController) FindById(ctx *gin.Context) {
	id := ctx.Param("id")
	intId, err := strconv.Atoi(id)
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
	}

	data, err := handler.service.FindByIdAndCalcuatePrice(intId)
	utils.HandleResponse(ctx, "Success", data, err)
}

func (handler *StorageUnitController) FindByStoreStorageTypeSize(ctx *gin.Context) {

	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
	}

	storeIdStr := ctx.Param("store_id")
	storageTypeIdStr := ctx.Param("storage_type_id")
	storageSizeIdStr := ctx.Param("storage_size_id") // ✅ Fixed param name

	storeId, err := strconv.Atoi(storeIdStr)
	if err != nil {
		utils.ErrorResponse(ctx, "Invalid store_id", http.StatusBadRequest)
		return
	}

	storageTypeId, err := strconv.Atoi(storageTypeIdStr)
	if err != nil {
		utils.ErrorResponse(ctx, "Invalid storage_type_id", http.StatusBadRequest)
		return
	}

	storageSizeId, err := strconv.Atoi(storageSizeIdStr)
	if err != nil {
		utils.ErrorResponse(ctx, "Invalid storage_size_id", http.StatusBadRequest)
		return
	}

	data, err := handler.service.FindByStoreStorageTypeSize(storeId, storageTypeId, storageSizeId, page, pageSize)
	utils.HandleResponse(ctx, "Success", data, err)
}
