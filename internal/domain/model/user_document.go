package model

import (
	"time"
)

type UserDocument struct {
	ID        int       `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int       `gorm:"index" json:"user_id"`
	Type      string    `gorm:"type:varchar(50)" json:"type"` // e.g., "NRIC", "UEN"
	Path      string    `gorm:"type:text" json:"path"`
	DelFlag   bool      `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
