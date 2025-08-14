package model

import (
	"time"
)

type PaymentTransactionLog struct {
	ID                   int                 `gorm:"primaryKey;autoIncrement" json:"id"`
	PaymentStatus        string              `gorm:"type:varchar(255)" json:"payment_status"`
	PaymentData          string              `gorm:"type:longtext" json:"payment_data"`
	PaymentTransactionId int                 `json:"payment_transaction_id"`
	PaymentTransaction   *PaymentTransaction `gorm:"foreignKey:PaymentTransactionId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"payment_transaction"`
	DelFlag              bool                `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	CreatedAt            time.Time           `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt            time.Time           `gorm:"autoUpdateTime" json:"updated_at"`
}
