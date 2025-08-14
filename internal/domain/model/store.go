package model

import (
	"time"
)

type Store struct {
	ID             int            `gorm:"primaryKey;autoIncrement" json:"id"`
	Name           string         `gorm:"type:varchar(255)" json:"name"`
	Slug           string         `gorm:"type:varchar(255);unique" json:"slug"`
	Description    string         `gorm:"type:longtext" json:"description"`
	CoverImgUrl    string         `gorm:"type:longtext" json:"cover_img_url"`
	ImageUrls      string         `gorm:"type:json" json:"img_urls"`
	Address        string         `gorm:"type:longtext" json:"address"`
	Phone          string         `gorm:"type:varchar(255)" json:"phone"`
	Email          string         `gorm:"type:varchar(255)" json:"email"`
	TransportInfo  string         `gorm:"type:longtext" json:"transport_info"`
	LocationIframe string         `gorm:"type:longtext" json:"location_iframe"`
	AccessHours    string         `gorm:"type:json" json:"access_hours"`
	CountryId      int            `json:"country_id"`
	Country        *Country       `gorm:"foreignKey:CountryId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"country"`
	StoreAmentity  []StoreAmenity `gorm:"many2many:stores_store_amenities;" json:"store_amenities"`
	StorageType    []StorageType  `gorm:"many2many:stores_storage_types;" json:"storage_types"`
	DelFlag        bool           `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt      time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
}

// access hours format
// {
//   "monday": {"open": "09:00", "close": "16:00"},
//   "tuesday": {"open": "09:00", "close": "16:00"},
//   "wednesday": {"open": "09:00", "close": "16:00"},
//   "thursday": {"open": "09:00", "close": "16:00"},
//   "friday": {"open": "09:00", "close": "16:00"},
//   "saturday": {"open": "closed", "close": "closed"},
//   "sunday": {"open": "closed", "close": "closed"},
//   "public_holidays": {"open": "closed", "close": "closed"}
// }
