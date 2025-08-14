package router

import (
	"worldstore-api/internal/handler/rest/controller"

	"github.com/gin-gonic/gin"
)

func StoreRoutes(ginRouter *gin.RouterGroup, storeController *controller.StoreController) {
	storeRoutes := ginRouter.Group("/stores")
	storeRoutes.GET("/:id", storeController.FindById)
	storeRoutes.GET("/slug/:slug", storeController.FindBySlug)
	storeRoutes.GET("", storeController.FindWithPagination)
}
