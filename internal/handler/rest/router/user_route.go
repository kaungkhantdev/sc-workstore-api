package router

import (
	"worldstore-api/internal/handler/rest/controller"
	"worldstore-api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func UserRoutes(ginRouter *gin.RouterGroup, userController *controller.UserController) {
	userRouter := ginRouter.Group("/users")
	userRouter.POST("", middleware.AuthMiddleware(), userController.Profile)
	userRouter.PUT("", middleware.AuthMiddleware(), userController.UpdateUser)
}
