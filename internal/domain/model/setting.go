package model

import "time"

type Setting struct {
	ID          int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"type:varchar(255)" json:"name"`
	Value       string    `gorm:"type:varchar(255)" json:"value"`
	Description string    `gorm:"type:varchar(255)" json:"description"`
	DelFlag     bool      `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
