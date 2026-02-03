package services

import (
	"errors"
	"fmt"
	"koperasi_gerai/internal/models"
	"koperasi_gerai/internal/repository"
	"koperasi_gerai/pkg/utils"
)

type UserService interface {
	GetAllUsers() ([]models.FindAllStruct, error)
	SearchUsers(params models.UserQueryParams) ([]models.User, int64, error)
	GetUnverifiedUsers() ([]models.User, error)
	VerifyUser(userID int, req models.VerificationRequest) (*models.User, error)
	GetDashboardAnalytics() (models.DashboardStats, error)
	UpdateProfile(userID int, req models.UpdateProfileRequest) error
	FindUserByID(userID int) (*models.User, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo}
}

func (s *userService) GetAllUsers() ([]models.FindAllStruct, error) {
	return s.repo.FindAll()
}

func (s *userService) SearchUsers(params models.UserQueryParams) ([]models.User, int64, error) {
	// Set default value jika kosong
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Limit <= 0 {
		params.Limit = 10
	}
	return s.repo.SearchUsers(params)
}

func (s *userService) GetUnverifiedUsers() ([]models.User, error) {
	return s.repo.GetUnverifiedUsers()
}

func (s *userService) VerifyUser(userID int, req models.VerificationRequest) (*models.User, error) {
	// 1. Update Status di Database
	// (Pastikan method repository ini sudah ada seperti diskusi sebelumnya)
	err := s.repo.UpdateVerification(userID, req.Status, req.Reason)
	if err != nil {
		return nil, err
	}

	// 2. AMBIL DATA USER TERBARU (PENTING!)
	// Kita butuh Email user untuk notifikasi & Data user untuk response JSON
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return nil, err
	}

	// 3. LOGIKA PENGIRIMAN EMAIL 📧
	subject := "Update Status Verifikasi Akun Koperasi"
	body := ""

	if req.Status == "verified" {
		body = fmt.Sprintf("Halo %s, Selamat! Akun Anda telah diverifikasi oleh Admin. Sekarang Anda dapat menggunakan fitur lengkap.", user.Name)
	} else if req.Status == "rejected" {
		body = fmt.Sprintf("Halo %s, Maaf verifikasi akun Anda ditolak. Alasan: %s. Silakan perbaiki data Anda.", user.Name, req.Reason)
	}

	// Panggil helper email kita (gunakan goroutine 'go' agar tidak memblokir proses response)
	go utils.SendEmail(user.Email, subject, body)

	// 4. Kembalikan object user
	return user, nil
}

func (s *userService) GetDashboardAnalytics() (models.DashboardStats, error) {
	return s.repo.GetDashboardStats()
}

// Contoh di dalam function UpdateProfile atau UploadKTP
func (s *userService) UpdateKTP(userID int, nik string, fileLocation string) error {

	// 1. Validasi Format NIK pakai Helper tadi
	isValid, message := utils.IsValidNIK(nik)
	if !isValid {
		return errors.New(message) // Return error: "Kode provinsi tidak valid", dll
	}

	// 2. Cek Uniqueness (NIK gak boleh kembar di DB)
	// Query ke DB: SELECT count(*) FROM users WHERE nik = ? AND id != ?
	// ...

	// 3. Simpan ke DB
	// ...
	return nil
}

func (s *userService) UpdateProfile(userID int, req models.UpdateProfileRequest) error {
	// 1. PANGGIL VALIDATOR NIK DI SINI 🕵️‍♂️
	// Sebelum simpan ke DB, kita cek dulu formatnya
	if isValid, msg := utils.IsValidNIK(req.NIK); !isValid {
		return errors.New(msg) // Return error: "Kode provinsi salah", "Panjang harus 16", dll
	}

	// 2. (Opsional) Cek apakah NIK sudah dipakai orang lain
	// existingUser, _ := s.repo.FindByNIK(req.NIK)
	// if existingUser != nil && existingUser.ID != userID {
	//     return errors.New("NIK sudah terdaftar")
	// }

	// 3. Update ke Repository
	return s.repo.UpdateUser(userID, req)
}

func (s *userService) FindUserByID(UserID int) (*models.User, error) {
	return s.repo.FindUserByID(UserID)
}
