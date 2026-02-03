package services

import (
	"errors"
	"fmt"
	"koperasi_gerai/internal/models"
	"koperasi_gerai/internal/repository"
	"koperasi_gerai/pkg/utils"
	"time"

	"firebase.google.com/go/auth"
	"github.com/google/uuid"
)

type AuthService interface {
	LoginAdmin(googleIDToken string) (*models.LoginResponse, error)
}

type authService struct {
	repo         repository.AdminRepository
	firebaseAuth *auth.Client
}

func NewAuthService(repo repository.AdminRepository, fbAuth *auth.Client) AuthService {
	return &authService{repo, fbAuth}
}

func (s *authService) LoginAdmin(googleIDToken string) (*models.LoginResponse, error) {
	// 1. Validasi Token Google
	payload, err := utils.ValidateGoogleToken(googleIDToken)
	if err != nil {
		fmt.Println("ID TOKEN:", googleIDToken)
		fmt.Println("ERROR BINDING JSON 2:", err.Error())
		return nil, err
	}

	// 2. CEK APAKAH EMAIL INI ADA DI TABEL ADMIN? 👮‍♂️
	// Kita cari data admin, pastikan function ini Join ke tabel User untuk dapat Nama/ID
	admin, err := s.repo.FindByEmail(payload.Email)

	// LOGIC PENOLAKAN (FAILED) ❌
	if err != nil {
		// Jika errornya "record not found" atau admin nil, berarti dia bukan admin
		return nil, errors.New("Login Failed: Akses ditolak, email anda tidak terdaftar sebagai admin")
	}

	// === LOGIC SUKSES (ADMIN KETEMU) ✅ ===

	// 3. Generate Token Koperasi (JWT Access Token)
	// Kita ambil data user dari struct admin (pastikan di Repo sudah di-Preload/Join)
	accessToken, _ := utils.GenerateJWT(admin.UserID, admin.Name, admin.User.Email, admin.Role)

	// 4. Generate Refresh Token (UUID)
	refreshTokenStr := uuid.New().String()
	refreshTokenExp := time.Now().Add(30 * 24 * time.Hour)

	// 5. Simpan Refresh Token ke DB (Update tabel Admin)
	// Gunakan logic Update yang tadi kita bahas (jangan Create baru)
	err = s.repo.SaveRefreshToken(admin.UserID, refreshTokenStr, refreshTokenExp, admin.Email)
	if err != nil {
		fmt.Println(err)
		return nil, errors.New("gagal menyimpan session login")
	}

	// 6. Return Data Lengkap
	return &models.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenStr,
		// User: admin.User, // Opsional: kembalikan data profil admin
	}, nil
}
