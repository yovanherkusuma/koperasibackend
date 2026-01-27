package models

import "time"

type AdminLogPermission struct {
	ID      int64 `gorm:"primaryKey;autoIncrement" json:"id"`
	AdminID int   `gorm:"column:admin_id;index" json:"admin_id"`

	// Kolom tambahan sesuai request
	GoogleUID string `gorm:"column:google_uid;size:100" json:"google_uid"`
	Name      string `gorm:"column:name;size:100" json:"name"`
	Role      string `gorm:"column:role;size:50" json:"role"`

	// Kolom teknis request
	HitMethod   string `gorm:"column:hit_method;size:10" json:"hit_method"`
	HitEndpoint string `gorm:"column:hit_endpoint;size:255" json:"hit_endpoint"`
	IP          string `gorm:"column:ip;size:50" json:"ip"`

	// Deskripsi aktivitas
	DescriptionPermission string `gorm:"column:description_permission;type:text" json:"description_permission"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (AdminLogPermission) TableName() string {
	return "admin_log_permissions"
}
