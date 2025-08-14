package router

import (
	"worldstore-api/internal/handler/rest/controller"

	"github.com/gin-gonic/gin"
)

func StorageTypeRoutes(ginRouter *gin.RouterGroup, storageTypeController *controller.StorageTypeController) {
	storageTypeRoutes := ginRouter.Group("/storage-types")
	storageTypeRoutes.GET("/:id", storageTypeController.FindById)
	storageTypeRoutes.GET("", storageTypeController.FindWithPagination)
}
