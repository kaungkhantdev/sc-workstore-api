package dto

type AuthSigUpRequest struct {
	FirstName   string `json:"first_name" validate:"required,min=2"`
	LastName    string `json:"last_name" validate:"required,min=1"`
	Email       string `json:"email" validate:"required"`
	Password    string `json:"password" validate:"required"`
	CountryCode string `json:"country_code" validate:"required"`
	Country     string `json:"country" validate:"required"`
	Phone       string `json:"phone" validate:"required"`
	CompanyName string `json:"company_name"`
	Otp         string `json:"otp"`
}

type AuthSigInRequest struct {
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type VerifyOtpRequest struct {
	OtpCode string `json:"otp_code" validate:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}
