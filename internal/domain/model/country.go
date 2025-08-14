package model

import (
	"time"
)

type Country struct {
	ID          int       `gorm:"primaryKey;autoIncrement" json:"id"`
	CountryName string    `gorm:"type:varchar(255)" json:"country_name"`
	CountryCode string    `gorm:"type:varchar(255)" json:"country_code"`
	PhoneCode   string    `gorm:"type:varchar(255)" json:"phone_code"`
	TimezoneId  int       `json:"timezone_id"`
	Timezone    *Timezone `gorm:"foreignKey:TimezoneId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"timezone"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
