package controller

import (
	"net/http"
	"strconv"
	"worldstore-api/internal/domain/service"
	"worldstore-api/internal/handler/rest/dto"
	"worldstore-api/internal/middleware"
	"worldstore-api/utils"

	"github.com/gin-gonic/gin"
)

type BookingController struct {
	service *service.BookingService
}

func NewBookingController(service *service.BookingService) *BookingController {
	return &BookingController{service: service}
}

func (handler *BookingController) BookAndReserve(ctx *gin.Context) {
	var input dto.BookAndReserveRequest

	if utils.BindAndValidate(ctx, &input) != nil {
		return
	}

	userId, err := middleware.GetUserID(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := handler.service.BookAndReserve(&input, userId)
	utils.HandleResponse(ctx, "Success", data, err)
}

func (handler *BookingController) FindByUserIdWithPagination(ctx *gin.Context) {

	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, err := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
		return
	}
	reserveStr := ctx.DefaultQuery("reserve", "false")
	reserve, err := strconv.ParseBool(reserveStr)
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
		return
	}

	userId, err := middleware.GetUserID(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := handler.service.FindByUserIdWithPagination(reserve, userId, page, pageSize)
	utils.HandleResponse(ctx, "Success", data, err)
}

func (handler *BookingController) FindById(ctx *gin.Context) {
	id := ctx.Param("id")
	intId, err := strconv.Atoi(id)
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := handler.service.FindById(intId)
	utils.HandleResponse(ctx, "Success", data, err)
}

func (handler *BookingController) ChangeBooking(ctx *gin.Context) {
	var input dto.ChangeReserveRequest

	if utils.BindAndValidate(ctx, &input) != nil {
		return
	}

	id := ctx.Param("id")
	intId, err := strconv.Atoi(id)
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := handler.service.ChangeReserveToBooking(intId, input.Reserve)
	utils.HandleResponse(ctx, "Success", data, err)
}
