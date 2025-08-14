package router

import (
	"worldstore-api/internal/handler/rest/controller"

	"github.com/gin-gonic/gin"
)

func TimezoneRoutes(ginRouter *gin.RouterGroup, timezoneController *controller.TimezoneController) {
	timezoneRoute := ginRouter.Group("/timezones")
	timezoneRoute.GET("/:id", timezoneController.FindById)
	timezoneRoute.GET("", timezoneController.FindWithPagination)
}
