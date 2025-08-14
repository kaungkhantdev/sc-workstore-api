package controller

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"worldstore-api/internal/domain/service"
	"worldstore-api/utils"

	"github.com/gin-gonic/gin"
)

type PaymentController struct {
	service *service.PaymentService
}

func NewPaymentController(service *service.PaymentService) *PaymentController {
	return &PaymentController{service: service}
}

func (handler *PaymentController) HandleWebhook(ctx *gin.Context) {
	const MaxBodyBytes = int64(65536)

	// Limit the size of the request body
	ctx.Request.Body = http.MaxBytesReader(ctx.Writer, ctx.Request.Body, MaxBodyBytes)

	// Read the request body
	payload, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading request body: %v\n", err)
		ctx.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}

	// Get the signature from header
	signature := ctx.GetHeader("Stripe-Signature")

	// Pass to service
	data, err := handler.service.HandleWebhook(payload, signature)

	// Use a custom util to respond (assuming you wrote it)
	utils.HandleResponse(ctx, "Success", data, err)
}
