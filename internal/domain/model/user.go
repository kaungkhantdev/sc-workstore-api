package model

import (
	"time"
)

type User struct {
	ID            int             `gorm:"primaryKey;autoIncrement" json:"id"`
	FirstName     string          `gorm:"type:varchar(255)" json:"first_name"`
	LastName      string          `gorm:"type:varchar(255)" json:"last_name"`
	Email         string          `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	UserName      string          `gorm:"type:varchar(255);uniqueIndex;not null" json:"username"`
	Password      string          `gorm:"type:varchar(255)" json:"password"`
	IsBusinessAcc bool            `gorm:"type:tinyint(1);default:0" json:"is_business_acc"`
	UserDetailId  int             `gorm:"default:null" json:"user_info_id"`
	UserDetail    *UserDetail     `gorm:"foreignKey:UserDetailId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"user_info"`
	UserDocument  []*UserDocument `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"user_documents"`
	DelFlag       bool            `gorm:"type:tinyint(1);default:0" json:"del_flag"`
	VerifyAt      *int64          `gorm:"default:null" json:"verify_at"`
	CreatedAt     time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
}
