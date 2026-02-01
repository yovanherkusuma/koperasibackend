package models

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
