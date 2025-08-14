package model

import (
	"time"
)

type UnitService struct {
	ID               int             `gorm:"primaryKey;autoIncrement" json:"id"`
	Price            float64         `gorm:"type:decimal(10,2)" json:"price"`
	StorageUnitId    int             `gorm:"index" json:"storage_unit_id"`
	StorageUnit      *StorageUnit    `gorm:"foreignKey:StorageUnitId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"storage_unit"`
	StorageServiceId int             `gorm:"index" json:"storage_service_id"`
	StorageService   *StorageService `gorm:"foreignKey:StorageServiceId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"storage_service"`
	DelFlag          bool            `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt        time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
}

func (UnitService) TableName() string {
	return "storage_unit_services"
}
