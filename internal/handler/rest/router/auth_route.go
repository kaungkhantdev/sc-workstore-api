package router

import (
	"worldstore-api/internal/handler/rest/controller"
	"worldstore-api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func AuthRoutes(ginRouter *gin.RouterGroup, authController *controller.AuthController, userController *controller.UserController) {
	authRouter := ginRouter.Group("/auth")
	authRouter.POST("/register", authController.Register)
	authRouter.POST("/login", authController.Login)
	authRouter.POST("/refresh", authController.RefreshToken)
	authRouter.POST("/verify-otp", middleware.AuthMiddleware(), authController.VerifyOtp)
	authRouter.GET("/me", middleware.AuthMiddleware(), userController.Profile)
}
