package rest

import (
	"net/http"

	config "worldstore-api/internal/config"
	"worldstore-api/internal/handler/rest/router"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func (s *Server) RegisterRoutes() http.Handler {
	ginDefaultRoute := gin.Default()

	ginDefaultRoute.Use(cors.New(config.GetCorsConfig()))

	ginDefaultRoute.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"data": "hello, welcome"})
	})

	routerGroup := ginDefaultRoute.Group("/api")
	ginRouter, controller := s.InitRoutes(routerGroup)

	router.UserRoutes(ginRouter, controller.UserController)
	router.AuthRoutes(ginRouter, controller.AuthController, controller.UserController)
	router.CountryRoutes(ginRouter, controller.CountryController)
	router.StoreRoutes(ginRouter, controller.StoreController)
	router.TimezoneRoutes(ginRouter, controller.TimezoneController)
	router.StorageTypeRoutes(ginRouter, controller.StorageTypeController)
	router.StorageSizeRoutes(ginRouter, controller.StorageSizeController)
	router.StorageUnitRoutes(ginRouter, controller.StorageUnitController)
	router.BookingRoutes(ginRouter, controller.BookingController)
	router.PaymentRoutes(ginRouter, controller.PaymentController)

	return ginDefaultRoute
}

func (s *Server) InitRoutes(ginRouter *gin.RouterGroup) (*gin.RouterGroup, *RestInit) {
	controller, err := NewRestInit()

	if err != nil {
		return ginRouter, nil
	}

	return ginRouter, controller
}
