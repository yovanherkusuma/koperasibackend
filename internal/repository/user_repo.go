package repository

import (
	"koperasi_gerai/internal/models"
	"time"

	"gorm.io/gorm"
)

type UserRepository interface {
	FindAll() ([]models.User, error)
	SearchUsers(params models.UserQueryParams) ([]models.User, int64, error)
	GetUnverifiedUsers() ([]models.User, error)
	VerifyUser(userID int) error
	GetDashboardStats() (models.DashboardStats, error)
	UpdateVerification(userID int, status string, reason string) error
	UpdateUser(userID int, req models.UpdateProfileRequest) error
	FindUserByID(id int) (*models.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db}
}

func (r *userRepository) FindAll() ([]models.User, error) {
	var users []models.User
	// Mengambil semua data users
	// Bisa ditambah .Omit("password") jika ada kolom password
	err := r.db.Find(&users).Error
	return users, err
}

func (r *userRepository) SearchUsers(params models.UserQueryParams) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	// 1. Inisialisasi Query Dasar
	query := r.db.Model(&models.User{})

	// --- BAGIAN YANG DIUBAH (FILTER ENUM) ---
	// Jika ada request filter status (tidak kosong), maka pasang filter
	if params.IsVerified != "" {
		// SQL: WHERE is_verified = 'verified' (misalnya)
		query = query.Where("is_verified = ?", params.IsVerified)
	}
	// ----------------------------------------

	// 3. SEARCH (Logika Complex OR dibungkus)
	if params.Search != "" {
		likeQuery := "%" + params.Search + "%"
		// PENTING: Gunakan r.db.Where(...) di dalam query.Where(...) untuk membuat kurung ( ... )
		// SQL Result: AND (name LIKE X OR email LIKE X ...)
		query = query.Where(
			r.db.Where("name LIKE ?", likeQuery).
				Or("email LIKE ?", likeQuery).
				Or("id_member = ?", params.Search).
				Or("nik = ?", params.Search).
				Or("phone_number LIKE ?", likeQuery).
				Or("CAST(id AS CHAR) = ?", params.Search),
		)
	}

	// 4. HITUNG TOTAL (Sebelum Pagination)
	// Ini penting agar frontend tau total halaman
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 5. SORTING (Updated At)
	if params.SortBy != "" {
		query = query.Order(params.SortBy)
	}

	// 6. PAGINATION (Offset & Limit)
	offset := (params.Page - 1) * params.Limit

	err = query.Offset(offset).Limit(params.Limit).Find(&users).Error

	return users, total, err
}

func (r *userRepository) GetUnverifiedUsers() ([]models.User, error) {
	var users []models.User
	// Cari user yang is_verified = 0 (false)
	// Kita urutkan dari yang terlama daftar (oldest first) biar antrian rapi
	err := r.db.Where("is_verified = ?", "pending").Order("created_at asc").Find(&users).Error
	return users, err
}

// 2. Update status jadi 1
func (r *userRepository) VerifyUser(userID int) error {
	// Update kolom is_verified menjadi 1 berdasarkan ID
	return r.db.Model(&models.User{}).Where("id = ?", userID).Update("is_verified", "verified").Error
}

func (r *userRepository) GetDashboardStats() (models.DashboardStats, error) {
	var stats models.DashboardStats

	// === A. PERSIAPAN WAKTU (Time Calculation) ===
	now := time.Now()

	// 1. Start of Day (Hari ini jam 00:00:00)
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	// 2. Start of Month (Tanggal 1 bulan ini jam 00:00:00)
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	// 3. Start of Week (Senin minggu ini jam 00:00:00)
	// Logika: Cari selisih hari ini dengan hari Senin terakhir
	weekday := int(now.Weekday()) // Minggu=0, Senin=1, ... Sabtu=6
	if weekday == 0 {
		weekday = 7 // Kita anggap Minggu adalah hari ke-7, agar Senin jadi hari ke-1
	}
	// Mundur ke belakang sebanyak (hari ini - 1)
	startOfWeek := startOfDay.AddDate(0, 0, -(weekday - 1))

	// 1. Hitung Total User
	r.db.Model(&models.User{}).Count(&stats.TotalUsers)

	// 2. Hitung Verified & Unverified
	r.db.Model(&models.User{}).Where("is_verified = ?", "verified").Count(&stats.TotalVerified)
	r.db.Model(&models.User{}).Where("is_verified = ?", "pending").Count(&stats.TotalPending)
	r.db.Model(&models.User{}).Where("is_verified = ?", "rejected").Count(&stats.TotalRejected)

	// 3. Hitung Gender (Sesuaikan stringnya dengan apa yang tersimpan di DB Anda)
	// Misal di DB tersimpan "Laki-laki" dan "Perempuan"
	r.db.Model(&models.User{}).Where("gender = ?", "Laki-laki").Count(&stats.GenderMale)
	r.db.Model(&models.User{}).Where("gender = ?", "Perempuan").Count(&stats.GenderFemale)

	// 3. Hitung Periode Waktu (NEW!)
	// Logic: created_at >= Waktu Mulai

	// Hari Ini
	r.db.Model(&models.User{}).
		Where("created_at >= ?", startOfDay).
		Count(&stats.NewUsersToday)

	// Minggu Ini
	r.db.Model(&models.User{}).
		Where("created_at >= ?", startOfWeek).
		Count(&stats.NewUsersThisWeek)

	// Bulan Ini
	r.db.Model(&models.User{}).
		Where("created_at >= ?", startOfMonth).
		Count(&stats.NewUsersThisMonth)

	// Catatan: Jika ingin lebih efisien (1 Query saja), bisa pakai Raw SQL,
	// tapi cara di atas lebih mudah dibaca untuk sekarang.

	return stats, nil
}

func (r *userRepository) UpdateVerification(userID int, status string, reason string) error {
	// Kita update kolom status dan reason sekaligus
	return r.db.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"is_verified":     status,
			"rejected_reason": reason,
		}).Error
}

func (r *userRepository) UpdateUser(userID int, req models.UpdateProfileRequest) error {
	// Kita gunakan map agar mapping nama kolom database-nya jelas
	updateData := map[string]interface{}{
		"name":         req.FullName, // Sesuaikan dengan nama kolom di DB
		"nik":          req.NIK,
		"phone_number": req.Phone,
		"address":      req.Address,

		// Opsional: Jika user update profil, mungkin kita mau ubah status verifikasi
		// jadi 'pending' lagi agar admin cek ulang?
		// "verification_status": "pending",
	}

	// Lakukan Update berdasarkan ID
	// Model(&models.User{}) memberitahu GORM tabel mana yang mau diupdate
	err := r.db.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(updateData).Error

	return err
}

func (r *userRepository) FindUserByID(id int) (*models.User, error) {
	var user models.User

	// Menggunakan .First() karena kita mencari berdasarkan Primary Key (ID)
	// Jika data tidak ketemu, GORM otomatis mengembalikan error 'Record Not Found'
	err := r.db.First(&user, id).Error

	if err != nil {
		return nil, err
	}

	// Mengembalikan pointer ke struct user (&user)
	return &user, nil
}
