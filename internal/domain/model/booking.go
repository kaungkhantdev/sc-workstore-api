package model

import (
	"time"
)

type BookingStatus string
type PaymentStatus string

const (
	// Possible booking statuses.
	BookingStatusPending   BookingStatus = "Pending"
	BookingStatusConfirmed BookingStatus = "Confirmed"
	BookingStatusCancelled BookingStatus = "Cancelled"
	BookingStatusCompleted BookingStatus = "Completed"
)

const (
	// Possible booking statuses.
	PaymentStatusPending   PaymentStatus = "Pending"
	PaymentStatusConfirmed PaymentStatus = "Confirmed"
	PaymentStatusCancelled PaymentStatus = "Cancelled"
	PaymentStatusCompleted PaymentStatus = "Completed"
)

type Booking struct {
	ID                  int                  `gorm:"primaryKey;autoIncrement" json:"id"`
	MoveIn              string               `gorm:"type:varchar(255)" json:"move_in"`
	MoveOut             string               `gorm:"type:varchar(255)" json:"move_out"`
	Reserve             bool                 `gorm:"type:tinyint(1);default:0" json:"reserve"`
	PaymentStatus       PaymentStatus        `gorm:"type:varchar(255)" json:"payment_status"`
	TaxAmount           float64              `gorm:"type:decimal(10,2)" json:"tax_amount"`
	TaxRatePercentage   string               `gorm:"type:varchar(255)" json:"tax_rate_percentage"`
	SubTotal            float64              `gorm:"type:decimal(10,2)" json:"sub_total"`
	Total               float64              `gorm:"type:decimal(10,2)" json:"total_price"`
	BookingStatus       BookingStatus        `gorm:"type:varchar(255)" json:"booking_status"` // Updated to use the enum type
	StorageUnitId       int                  `json:"storage_unit_id"`
	StorageUnit         *StorageUnit         `gorm:"foreignKey:StorageUnitId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"storage_unit"`
	UserId              int                  `json:"user_id"`
	User                *User                `gorm:"foreignKey:UserId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"user"`
	PaymentTransactions []PaymentTransaction `gorm:"foreignKey:BookingId" json:"payment_transactions"`
	DelFlag             bool                 `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt           time.Time            `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time            `gorm:"autoUpdateTime" json:"updated_at"`
}
