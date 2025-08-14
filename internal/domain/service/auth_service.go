package service

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"worldstore-api/internal/domain/model"
	"worldstore-api/internal/handler/rest/dto"
	"worldstore-api/pkg/generate_otp"
	"worldstore-api/pkg/jwt"
	"worldstore-api/pkg/mail"
	"worldstore-api/pkg/making_hash"
)

type AuthService struct {
	userService *UserService
	mailService *mail.EmailService
}

func NewAuthService(userService *UserService, mailService *mail.EmailService) *AuthService {
	return &AuthService{userService: userService, mailService: mailService}
}

func (service *AuthService) Signup(input dto.AuthSigUpRequest) (map[string]string, error) {

	// check if email already exists
	_, err := service.userService.FindByEmailUser(input.Email)
	if err == nil {
		return nil, errors.New("email already exists")
	}

	// generate otp
	otp, err := generate_otp.GenerateOtp(6)
	if err != nil {
		return nil, errors.New("otp generate error")
	}
	input.Otp = otp

	data, err := service.createUser(input)
	if err != nil {
		return nil, errors.New(err.Error())
	}

	tokens, err := service.tokens(data.ID, false)
	if err != nil {
		return nil, errors.New(err.Error())
	}

	// send otp
	service.authSendOtpEmail(otp, input.Email)

	return service.authBuildRes(data, false, tokens)
}

func (service *AuthService) VerifyOtp(userId int, otp string) (map[string]string, error) {
	user, err := service.userService.FindOneById(userId)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if user.VerifyAt != nil {
		return nil, errors.New("email has already verified")
	}

	if user.UserDetail.OtpCode != otp {
		return nil, errors.New("otp not match")
	}

	user.VerifyAt = new(int64) // Initialize the pointer
	*user.VerifyAt = time.Now().Unix()
	_, err = service.userService.UpdateUser(userId, &user)
	if err != nil {
		return nil, errors.New("can't update user verifity at.")
	}
	return service.tokens(userId, false)
}

func (service *AuthService) Signin(input dto.AuthSigInRequest) (map[string]string, error) {

	user, err := service.userService.FindByEmailUser(input.Email)
	if err != nil {
		return nil, err
	}

	// check password
	if !making_hash.CheckPasswordHash(input.Password, user.Password) {
		return nil, errors.New("Email or password doesn't match.")
	}

	if user.VerifyAt == nil {
		return nil, errors.New("Email need to verify")
	}

	return service.tokens(user.ID, false)
}

// private methods
func (service *AuthService) createUser(input dto.AuthSigUpRequest) (model.User, error) {
	// Hash the password before storing
	hashedPassword, err := making_hash.MakeHashPassword(input.Password)
	if err != nil {
		return model.User{}, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create a new User with the input data
	newUser := model.User{
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Email:     input.Email,
		UserName:  strings.Split(input.Email, "@")[0],
		Password:  hashedPassword,
		UserDetail: &model.UserDetail{
			CountryCode: input.CountryCode,
			Country:     input.Country,
			Phone:       input.Phone,
			OtpCode:     input.Otp,
		},
	}

	// If the user is a business account, set the related fields
	if input.CompanyName != "" {
		newUser.IsBusinessAcc = true
		newUser.UserDetail.CompanyName = input.CompanyName
	}

	// Return the new user
	return service.userService.CreateUser(&newUser)
}

func (service *AuthService) authBuildRes(user model.User, showOnlyTokenAccess bool, token map[string]string) (map[string]string, error) {
	response := map[string]string{
		"email":     user.Email,
		"user_name": user.UserName,
	}

	if showOnlyTokenAccess {
		response["access_token"] = token["access_token"]
	} else {
		response["refresh_token"] = token["refresh_token"]
		response["access_token"] = token["access_token"]
	}

	return response, nil
}

func (service *AuthService) tokens(userId int, makeOnlyAccessToken bool) (map[string]string, error) {
	accessToken, err := jwt.GenerateJWT(userId, jwt.GetJWTSecret(), jwt.GetJWTExpireMinutes())
	if err != nil {
		return map[string]string{}, errors.New(err.Error())
	}

	if makeOnlyAccessToken {
		return map[string]string{
			"access_token": accessToken,
		}, nil
	}

	refreshToken, err := jwt.GenerateJWT(userId, jwt.GetJWTRefreshTokenSecret(), jwt.GetJWTRefreshTokenExpireMinutes())
	if err != nil {
		return map[string]string{}, errors.New(err.Error())
	}
	return map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}, nil
}

func (service *AuthService) authSendOtpEmail(otp, email string) (string, error) {
	data := map[string]string{
		"OTP": otp,
	}

	// send otp via email
	err := service.mailService.SendEmail(
		[]string{email},
		"Testing",
		"email_template.html",
		data,
		nil,
		nil,
		nil,
	)

	if err != nil {
		log.Printf("Failed to send OTP via email: %v", err)
		return "", errors.New("failed to send OTP")
	}

	return "Otp code has just sent.", nil
}

func (service *AuthService) VerifyAccessToken(token string) (int, error) {
	claims, err := jwt.VerifyJWT(token, jwt.GetJWTSecret())
	if err != nil {
		return 0, errors.New(err.Error())
	}

	return claims.UserId, nil
}

func (service *AuthService) RefreshToken(token string) (map[string]string, error) {
	claims, err := jwt.VerifyJWT(token, jwt.GetJWTRefreshTokenSecret())
	if err != nil {
		return map[string]string{}, errors.New(err.Error())
	}

	tokens, err := service.tokens(claims.UserId, false)
	if err != nil {
		return map[string]string{}, errors.New(err.Error())
	}

	return tokens, nil
}
