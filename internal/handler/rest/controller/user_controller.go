package controller

import (
	"net/http"
	"worldstore-api/internal/domain/service"
	"worldstore-api/internal/handler/rest/dto"
	"worldstore-api/internal/middleware"
	"worldstore-api/utils"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	service *service.UserService
}

func NewUserController(service *service.UserService) *UserController {
	return &UserController{
		service: service,
	}
}

func (handler *UserController) Profile(ctx *gin.Context) {
	userId, err := middleware.GetUserID(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := handler.service.FindOneById(userId)
	utils.HandleResponse(ctx, "Success", data, err)
}

func (handler *UserController) UpdateUser(ctx *gin.Context) {
	var input dto.UserUpdateRequest

	if utils.BindAndValidate(ctx, &input) != nil {
		return
	}

	userId, err := middleware.GetUserID(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := handler.service.UpdateUserWithDetail(userId, &input)
	utils.HandleResponse(ctx, "Success", data, err)
}
