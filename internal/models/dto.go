package models

import (
	"time"

	"gorm.io/gorm"
)

// DashboardStats adalah bentuk JSON yang akan diterima Frontend
type DashboardStats struct {
	TotalUsers    int64 `json:"total_users"`
	TotalVerified int64 `json:"total_verified"`
	TotalPending  int64 `json:"total_pending"`
	TotalRejected int64 `json:"total_rejected"`

	GenderMale   int64 `json:"gender_male"`
	GenderFemale int64 `json:"gender_female"`

	NewUsersToday     int64 `json:"new_users_today"`
	NewUsersThisWeek  int64 `json:"new_users_this_week"`
	NewUsersThisMonth int64 `json:"new_users_this_month"`
}

type VerificationRequest struct {
	// Admin harus kirim: "verified" atau "rejected"
	Status string `json:"status" binding:"required,oneof=verified rejected"`

	// Wajib diisi KALO status == "rejected"
	Reason string `json:"reason"`
}

type UpdateProfileRequest struct {
	FullName string `json:"full_name" binding:"required"`
	NIK      string `json:"nik" binding:"required"` // NIK wajib diisi di tahap ini
	Phone    string `json:"phone"`
	Address  string `json:"address"`
}

type UserQueryParams struct {
	Page       int    `json:"page"`
	Limit      int    `json:"limit"`
	Search     string `json:"search"`
	IsVerified string `json:"is_verified"` // Pakai pointer agar bisa membedakan false vs nil (tidak difilter)
	SortBy     string `json:"sort_by"`     // Contoh: "updated_at desc"
}

type LoginResponse struct {
	AccessToken  string `json:"access_token"`  // Token JWT (15 menit - 1 jam)
	RefreshToken string `json:"refresh_token"` // Token UUID (30 hari)
	// User         User   `json:"user"`          // Data profil user (ID, Nama, Role, dll)
}

type FindAllStruct struct {
	ID             int64          `json:"id"`
	IDMember       *string        `json:"id_member"`
	GoogleUID      *string        `json:"google_uid"`
	Name           string         `json:"name"`
	Email          string         `json:"email"`
	NIK            *string        `json:"nik"`
	Gender         *string        `json:"gender"`
	IsVerified     string         `json:"is_verified"`
	RejectedReason *string        `json:"rejected_reason,omitempty"` // Tampil kalau ada isinya aja
	GooglePicture  *string        `json:"google_picture"`
	ProfilePicture *string        `json:"profile_picture"`
	ActiveAs       *string        `json:"active_as"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"` // Support Soft Delete
}
