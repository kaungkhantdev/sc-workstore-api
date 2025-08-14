package model

import (
	"time"
)

type UserDetail struct {
	ID            int       `gorm:"primaryKey;autoIncrement" json:"id"`
	CompanyName   string    `gorm:"type:varchar(255)" json:"company_name"`
	Country       string    `gorm:"type:varchar(255)" json:"country"`
	CountryCode   string    `gorm:"type:varchar(255)" json:"country_code"`
	Phone         string    `gorm:"type:varchar(255)" json:"phone"`
	PostalCode    string    `gorm:"type:varchar(255)" json:"postal_code"`
	Address       string    `gorm:"type:text" json:"address"`
	NricFinNumber string    `gorm:"type:varchar(255)" json:"nric_fin_number"`
	UenNumber     string    `gorm:"type:varchar(255)" json:"uen_number"`
	OtpCode       string    `gorm:"type:varchar(255)" json:"otp_code"`
	DelFlag       bool      `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
