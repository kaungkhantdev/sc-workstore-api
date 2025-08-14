package router

import (
	"worldstore-api/internal/handler/rest/controller"

	"github.com/gin-gonic/gin"
)

func StorageUnitRoutes(ginRouter *gin.RouterGroup, storageUnitController *controller.StorageUnitController) {
	storageUnitRoutes := ginRouter.Group("/storage-units")
	storageUnitRoutes.GET("/:id", storageUnitController.FindById)
	storageUnitRoutes.GET("/get-all/:store_id/:storage_type_id/:storage_size_id", storageUnitController.FindByStoreStorageTypeSize)
	storageUnitRoutes.GET("", storageUnitController.FindWithPagination)
}
