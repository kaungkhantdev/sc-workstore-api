package router

import (
	"worldstore-api/internal/handler/rest/controller"
	"worldstore-api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func BookingRoutes(ginRouter *gin.RouterGroup, bookingController *controller.BookingController) {
	bookingRouter := ginRouter.Group("/bookings")
	bookingRouter.POST("/book-reserve", middleware.AuthMiddleware(), bookingController.BookAndReserve)
	bookingRouter.GET("", middleware.AuthMiddleware(), bookingController.FindByUserIdWithPagination)
	bookingRouter.GET("/:id", middleware.AuthMiddleware(), bookingController.FindById)
	bookingRouter.PUT("/:id", middleware.AuthMiddleware(), bookingController.ChangeBooking)
}
