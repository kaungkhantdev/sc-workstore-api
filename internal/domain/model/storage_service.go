package model

import (
	"time"
)

type StorageService struct {
	ID          int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"type:varchar(255)" json:"name"`
	ServiceCode string    `gorm:"type:varchar(255)" json:"service_code"`
	Description string    `gorm:"type:longtext" json:"description"`
	Price       float64   `gorm:"type:decimal(10,2)" json:"price"`
	DelFlag     bool      `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
