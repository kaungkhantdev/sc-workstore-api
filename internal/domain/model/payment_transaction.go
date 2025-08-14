package model

import (
	"time"
)

type PaymentTransaction struct {
	ID                    int             `gorm:"primaryKey;autoIncrement" json:"id"`
	Amount                float64         `gorm:"type:decimal(10,2)" json:"amount"`
	Currency              string          `gorm:"type:varchar(10)" json:"currency"`
	PaymentStatus         string          `gorm:"type:varchar(255)" json:"payment_status"`
	ExternalTransactionID *string         `gorm:"type:varchar(255)" json:"external_transaction_id"`
	PaymentMethod         string          `gorm:"type:varchar(255)" json:"payment_method"`
	PaymentGatewayId      int             `json:"payment_gateway_id"`
	PaymentGateway        *PaymentGateway `gorm:"foreignKey:PaymentGatewayId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"payment_gateway"`
	BookingId             int             `json:"booking_id"`
	Booking               *Booking        `gorm:"foreignKey:BookingId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"booking"`
	DelFlag               bool            `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt             time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt             time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
}
