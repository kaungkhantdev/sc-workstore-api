package dto

type UserUpdateRequest struct {
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	CompanyName   string `json:"company_name"`
	Country       string `json:"country"`
	CountryCode   string `json:"country_code"`
	Phone         string `json:"phone"`
	PostalCode    string `json:"postal_code"`
	Address       string `json:"address"`
	NricFinNumber string `json:"nric_fin_number"`
	UenNumber     string `json:"uen_number"`
}
