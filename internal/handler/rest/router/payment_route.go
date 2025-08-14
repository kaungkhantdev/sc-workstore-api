package router

import (
	"worldstore-api/internal/handler/rest/controller"

	"github.com/gin-gonic/gin"
)

func PaymentRoutes(ginRouter *gin.RouterGroup, paymentController *controller.PaymentController) {
	paymentRouter := ginRouter.Group("/payments")
	paymentRouter.POST("/webhook", paymentController.HandleWebhook)
}
