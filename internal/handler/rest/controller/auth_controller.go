package controller

import (
	"net/http"
	"worldstore-api/internal/domain/service"
	"worldstore-api/internal/handler/rest/dto"
	"worldstore-api/internal/middleware"
	"worldstore-api/utils"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *service.AuthService
}

func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

func (handler *AuthController) Register(ctx *gin.Context) {
	var input dto.AuthSigUpRequest

	if utils.BindAndValidate(ctx, &input) != nil {
		return
	}

	data, err := handler.authService.Signup(input)
	utils.SetAuthCookies(ctx, data["access_token"], data["refresh_token"])
	utils.HandleResponse(ctx, "Success", "Successfully Sign up", err)
}

func (handler *AuthController) Login(ctx *gin.Context) {
	var input dto.AuthSigInRequest

	if utils.BindAndValidate(ctx, &input) != nil {
		return
	}

	data, err := handler.authService.Signin(input)
	utils.SetAuthCookies(ctx, data["access_token"], data["refresh_token"])
	utils.HandleResponse(ctx, "Success", "Successfully Sign up", err)
}

func (handler *AuthController) VerifyOtp(ctx *gin.Context) {
	var input dto.VerifyOtpRequest

	if utils.BindAndValidate(ctx, &input) != nil {
		return
	}

	userId, err := middleware.GetUserID(ctx)
	if err != nil {
		utils.ErrorResponse(ctx, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := handler.authService.VerifyOtp(userId, input.OtpCode)
	utils.SetAuthCookies(ctx, data["access_token"], data["refresh_token"])
	utils.HandleResponse(ctx, "Success", "Successfully Verified", err)
}

func (handler *AuthController) RefreshToken(ctx *gin.Context) {

	var inputs dto.RefreshTokenRequest

	if utils.BindAndValidate(ctx, &inputs) != nil {
		return
	}

	data, err := handler.authService.RefreshToken(inputs.RefreshToken)
	utils.SetAuthCookies(ctx, data["access_token"], data["refresh_token"])

	utils.HandleResponse(ctx, "Success", "Successfully Refreshed", err)
}
