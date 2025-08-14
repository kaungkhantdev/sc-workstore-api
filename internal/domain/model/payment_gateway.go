package model

import "time"

type PaymentGateway struct {
	ID                int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name              string    `gorm:"type:varchar(255)" json:"name"`
	UniqueName        string    `gorm:"type:varchar(255)" json:"unique_name"`
	TaxRatePercentage string    `gorm:"type:varchar(255)" json:"tax_rate_percentage"`
	HostUrl           string    `gorm:"type:text;default:null" json:"host_url"`
	Active            bool      `gorm:"type:tinyint(1);default:0" json:"active"`
	DelFlag           bool      `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
