package models

type AdminPermission struct {
	ID     int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Role   string `gorm:"type:varchar(50);index" json:"role"` // Contoh: "admin", "editor"
	Path   string `gorm:"type:varchar(255)" json:"path"`      // Contoh: "/api/v1/users"
	Method string `gorm:"type:varchar(10)" json:"method"`     // Contoh: "GET", "POST"
}

func (AdminPermission) TableName() string {
	return "admin_permission"
}
