package model

import (
	"time"
)

type StorageType struct {
	ID          int           `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string        `gorm:"type:varchar(255)" json:"name"`
	Description string        `gorm:"type:longtext" json:"description"`
	ImageUrl    string        `gorm:"type:longtext" json:"img_url"`
	DelFlag     bool          `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	StoreSize   []StorageSize `gorm:"many2many:storage_types_sizes;" json:"storage_sizes"`
	CreatedAt   time.Time     `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time     `gorm:"autoUpdateTime" json:"updated_at"`
}
