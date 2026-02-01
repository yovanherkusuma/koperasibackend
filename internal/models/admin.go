package models

import "time"

// type AdminLogLogin struct {
// 	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
// 	AdminID   int64     `gorm:"not null" json:"admin_id"`
// 	IPAddress string    `gorm:"type:varchar(50)" json:"ip_address"` // Mencatat IP
// 	UserAgent string    `gorm:"type:text" json:"user_agent"`        // Mencatat Browser/Device
// 	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

// 	// Optional: Relasi agar bisa preload data adminnya
// 	Admin Admin `gorm:"foreignKey:AdminID"`
// }

type RefreshToken struct {
	ID        uint   `gorm:"primaryKey"`
	UserID    int64  `gorm:"index"`
	Token     string `gorm:"type:varchar(255);index"` // UUID
	ExpiresAt time.Time
}
