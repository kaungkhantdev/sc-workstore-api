package model

import (
	"time"
)

type StorageUnit struct {
	ID              int              `gorm:"primaryKey;autoIncrement" json:"id"`
	Name            string           `gorm:"type:varchar(255)" json:"name"`
	Description     string           `gorm:"type:longtext" json:"description"`
	Size            *int             `gorm:"type:integer" json:"size"`
	Price           float64          `gorm:"type:decimal(10,2)" json:"price"`
	Quntity         int              `gorm:"type:integer" json:"quantity"`
	Occupied        int              `gorm:"type:integer;default:0" json:"occupied"`
	StoreId         int              `json:"store_id"`
	Store           *Store           `gorm:"foreignKey:StoreId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"store"`
	StorageTypeId   int              `json:"storage_type_id"`
	StorageType     *StorageType     `gorm:"foreignKey:StorageTypeId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"storage_type"`
	StorageSizeId   int              `json:"storage_size_id"`
	StorageSize     *StorageSize     `gorm:"foreignKey:StorageSizeId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"storage_size"`
	StorageAmentity []StorageAmenity `gorm:"many2many:storage_unit_amenities;" json:"storage_amenities"`
	DelFlag         bool             `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt       time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
}
