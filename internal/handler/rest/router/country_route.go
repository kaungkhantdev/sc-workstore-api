package router

import (
	"worldstore-api/internal/handler/rest/controller"

	"github.com/gin-gonic/gin"
)

func CountryRoutes(ginRouter *gin.RouterGroup, countryController *controller.CountryController) {
	countryRoute := ginRouter.Group("/countries")
	countryRoute.GET("/:id", countryController.FindById)
	countryRoute.GET("", countryController.FindWithPagination)
}
