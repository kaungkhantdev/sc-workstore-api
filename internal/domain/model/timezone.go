package model

import "time"

type Timezone struct {
	ID              int       `gorm:"primaryKey;autoIncrement" json:"id"`
	TimezoneName    string    `gorm:"type:varchar(255)" json:"timezone_name"`
	GMTOffset       string    `gorm:"type:varchar(255)" json:"gmt_offset"`
	GMTAbbreviation string    `gorm:"type:varchar(255)" json:"gmt_abbreviatioin"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
