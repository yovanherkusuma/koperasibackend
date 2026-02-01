package repository

import (
	"koperasi_gerai/internal/models"
	"time"

	"gorm.io/gorm"
)

type AdminRepository interface {
	FindByGoogleUID(uid string) (*models.Admin, error)
	CreateAdminWithUser(admin *models.Admin, user *models.User) error
	UpdateRefreshToken(adminID int, refreshToken string) error
	FindByRefreshToken(refreshToken string) (*models.Admin, error)
	FindByID(id int) (*models.Admin, error)
	CreateLoginLog(log *models.AdminLogLogin) error
	FindByEmail(email string) (*models.Admin, error)
	CreateUser(user models.User) (*models.User, error)
	SaveRefreshToken(userID int64, token string, expiration time.Time, userEmail string) error
}

type adminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepository{db}
}

func (r *adminRepository) FindByID(id int) (*models.Admin, error) {
	var admin models.Admin
	err := r.db.Where("id = ?", id).First(&admin).Error
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

func (r *adminRepository) UpdateRefreshToken(adminID int, refreshToken string) error {
	// Update kolom refresh_token milik admin tertentu
	return r.db.Model(&models.Admin{}).Where("id = ?", adminID).Update("refresh_token", refreshToken).Error
}

// Implementasi Cari by Refresh Token
func (r *adminRepository) FindByRefreshToken(refreshToken string) (*models.Admin, error) {
	var admin models.Admin
	// Cari admin yang punya token ini
	err := r.db.Where("refresh_token = ?", refreshToken).First(&admin).Error
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

func (r *adminRepository) FindByGoogleUID(uid string) (*models.Admin, error) {
	var admin models.Admin
	// Query: Select * form admins where google_uid = ? JOIN roles...
	err := r.db.Where("google_uid = ?", uid).First(&admin).Error
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

// 2. Menyimpan Admin Baru + User Baru (TRANSACTION)
func (r *adminRepository) CreateAdminWithUser(admin *models.Admin, user *models.User) error {
	// Kita gunakan Transaction Block dari GORM
	// Jika return nil -> Commit (Simpan Permanen)
	// Jika return error -> Rollback (Batalkan semua perubahan)
	return r.db.Transaction(func(tx *gorm.DB) error {

		// Langkah A: Simpan data ke tabel 'users'
		if err := tx.Create(user).Error; err != nil {
			return err // Gagal simpan user -> Rollback
		}

		// Langkah B: User berhasil disimpan, kita dapat ID-nya (Auto Increment)
		// Set ID tersebut ke foreign key di struct admin
		admin.UserID = user.ID

		// Pastikan field relasi lain juga terisi jika struct Admin belum lengkap
		// if admin.GoogleUID == "" {
		// 	admin.GoogleUID = user.GoogleUID
		// }
		// if admin.Email == "" {
		// 	admin.Email = user.Email
		// }

		// Langkah C: Simpan data ke tabel 'admins'
		if err := tx.Create(admin).Error; err != nil {
			return err // Gagal simpan admin -> Rollback
		}

		// Sukses semua
		return nil
	})
}

func (r *adminRepository) CreateLoginLog(log *models.AdminLogLogin) error {
	return r.db.Create(log).Error
}

func (r *adminRepository) FindByEmail(email string) (*models.Admin, error) {
	var admin models.Admin
	err := r.db.Where("email = ?", email).First(&admin).Error
	if err != nil {
		return nil, err // Return error jika user tidak ditemukan
	}
	return &admin, nil
}

func (r *adminRepository) CreateUser(user models.User) (*models.User, error) {
	err := r.db.Create(&user).Error
	return &user, err
}

func (r *adminRepository) SaveRefreshToken(userID int64, token string, expiration time.Time, userEmail string) error {
	err := r.db.Model(&models.Admin{}).
		Where("user_id = ?", userID). // Sesuaikan: 'user_id' atau 'email' tergantung struktur DB Anda
		Updates(map[string]interface{}{
			"refresh_token": token,
			// "token_expires_at": expiration, // Pastikan nama kolom di DB sesuai
		}).Error

	return err
}
