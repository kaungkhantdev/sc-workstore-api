package router

import (
	"worldstore-api/internal/handler/rest/controller"

	"github.com/gin-gonic/gin"
)

func StorageSizeRoutes(ginRouter *gin.RouterGroup, storageSizeController *controller.StorageSizeController) {
	storageSizeRoutes := ginRouter.Group("/storage-sizes")
	storageSizeRoutes.GET("/:id", storageSizeController.FindById)
	storageSizeRoutes.GET("", storageSizeController.FindWithPagination)
}
