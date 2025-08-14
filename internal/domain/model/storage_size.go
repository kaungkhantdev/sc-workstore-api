package model

import (
	"time"
)

type StorageSize struct {
	ID          int       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"type:varchar(255)" json:"name"`
	Description string    `gorm:"type:longtext" json:"description"`
	MinSize     *int      `gorm:"type:integer" json:"min_size"`
	MaxSize     *int      `gorm:"type:integer" json:"max_size"`
	ImageUrl    string    `gorm:"type:longtext" json:"img_url"`
	DelFlag     bool      `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
