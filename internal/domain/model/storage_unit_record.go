package model

import (
	"time"
)

type StorageUnitRecord struct {
	ID                int          `gorm:"primaryKey;autoIncrement" json:"id"`
	Price             float64      `gorm:"type:decimal(10,2)" json:"price"`
	Tax               float64      `gorm:"type:decimal(10,2)" json:"tax"`
	TaxRatePercentage string       `gorm:"type:varchar(255)" json:"tax_rate_percentage"`
	BookingId         int          `json:"booking_id"`
	Booking           *Booking     `gorm:"foreignKey:BookingId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"booking"`
	StorageUnitId     int          `json:"storage_unit_id"`
	StorageUnit       *StorageUnit `gorm:"foreignKey:StorageUnitId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"storage_unit"`
	StorageServiceId  int          `json:"storage_service_id"`
	StorageServices   string       `gorm:"type:json" json:"storage_services"`
	DelFlag           bool         `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt         time.Time    `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time    `gorm:"autoUpdateTime" json:"updated_at"`
}
