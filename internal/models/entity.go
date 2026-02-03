package models

import (
	"time"

	"gorm.io/gorm"
)

type Role struct {
	ID          int    `gorm:"primaryKey" json:"id"`
	Name        string `json:"name"` // super_admin, finance
	Description string `json:"description"`
}

// ==========================================
// MODEL USERS (Sesuai SQL Schema)
// ==========================================
type User struct {
	ID            int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	IDMember      *string    `gorm:"unique;column:id_member" json:"id_member"` // Pointer agar bisa NULL di DB
	GoogleUID     *string    `gorm:"column:google_uid" json:"google_uid"`
	Name          string     `gorm:"column:name" json:"name"`
	Email         string     `gorm:"unique;column:email" json:"email"`
	NPWP          *string    `gorm:"column:npwp" json:"npwp"`
	NIK           *string    `gorm:"unique;column:nik" json:"nik"`
	PlaceOfBirth  *string    `gorm:"column:place_of_birth" json:"place_of_birth"`
	Birth         *time.Time `gorm:"column:birth;type:date" json:"birth"` // Pointer agar bisa NULL
	Gender        *string    `gorm:"column:gender" json:"gender"`
	Address       *string    `gorm:"column:address" json:"address"`
	PosCode       *string    `gorm:"column:pos_code" json:"pos_code"`
	Religion      *string    `gorm:"column:religion" json:"religion"`
	MaritalStatus *string    `gorm:"column:marital_status" json:"marital_status"`
	Job           *string    `gorm:"column:job" json:"job"`
	Citizenship   *string    `gorm:"column:citizenship" json:"citizenship"`
	ActivePeriod  *string    `gorm:"column:active_period" json:"active_period"`
	BloodType     *string    `gorm:"column:blood_type" json:"blood_type"`
	PhoneNumber   *string    `gorm:"column:phone_number" json:"phone_number"`

	// is_verified tinyint(1) -> bool di Go
	IsVerified string `gorm:"type:enum('none','pending','verified','rejected');default:'pending'" json:"is_verified"`

	RejectedReason   *string `gorm:"column:rejected_reason" json:"rejected_reason"`
	RegisterLocation *string `gorm:"column:register_location" json:"register_location"`
	RegisterIP       *string `gorm:"column:register_ip" json:"register_ip"`

	// Foto-foto
	KTPPicture     *string `gorm:"column:ktp_picture" json:"ktp_picture"`
	ProfilePicture *string `gorm:"column:profile_picture" json:"profile_picture"`
	GooglePicture  *string `gorm:"column:google_picture" json:"google_picture"`

	LastEducation *string `gorm:"column:last_education" json:"last_education"`
	ActiveAs      *string `gorm:"column:active_as" json:"active_as"`
	MotherName    *string `gorm:"column:mother_name" json:"mother_name"` // Encrypted logic handled in service ideally

	// Timestamps
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"` // Support Soft Delete
}

type Admin struct {
	ID           int       `gorm:"primaryKey" json:"id"`
	UserID       int64     `json:"user_id"` // Foreign Key ke User
	User         User      `gorm:"foreignKey:UserID" json:"user"`
	Role         string    `gorm:"column:role" json:"role"`
	GoogleUID    string    `json:"google_uid"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	RefreshToken string    `json:"refresh_token"`
}

type AdminLogLogin struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	AdminID   int       `gorm:"not null" json:"admin_id"`
	IPAddress string    `gorm:"type:varchar(50)" json:"ip_address"` // Mencatat IP
	UserAgent string    `gorm:"type:text" json:"user_agent"`        // Mencatat Browser/Device
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Optional: Relasi agar bisa preload data adminnya
	Admin Admin `gorm:"foreignKey:AdminID"`
}

// Struct untuk payload login dari Frontend
type LoginRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}
