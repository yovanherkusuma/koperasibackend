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
	UpdateFCMToken(adminID int64, token string) error
	GetTokensByRole(role string) ([]string, error)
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
		return nil, err
	}

	// 2. CEK APAKAH EMAIL INI ADA DI TABEL ADMIN? 👮‍♂️
	// Kita cari data admin, pastikan function ini Join ke tabel User untuk dapat Nama/ID
	admin, err := s.repo.FindByEmail(payload.Email)

	// === 🔥 MODIFIKASI: AUTO REGISTER (TEMPORARY) 🔥 ===
	if err != nil {
		// Jika tidak ketemu, kita buat baru!
		fmt.Println("⚠️ User tidak ditemukan, melakukan Auto-Register untuk Testing...")

		googleUID := payload.UID

		newAdmin := &models.Admin{
			User: models.User{
				Name:       payload.Name,
				Email:      payload.Email,
				GoogleUID:  &googleUID, // Set default role
				IsVerified: "verified", // Langsung verif biar bisa login
			},
			Role: "auditor", // Set role admin juga
		}

		// Panggil Repo untuk simpan (Lihat langkah 2 dibawah)
		createdAdmin, errCreate := s.repo.CreateTestAdmin(newAdmin)
		if errCreate != nil {
			return nil, fmt.Errorf("gagal auto-register: %v", errCreate)
		}

		// Override variabel 'admin' dengan yang baru dibuat
		admin = createdAdmin

		// === 🔔 TRIGGER NOTIFIKASI USER BARU DISINI ===
		go func() {
			// 1. Ambil Token semua Admin LAINNYA (misal Super Admin)
			targetRole := "auditor"
			tokens, _ := s.repo.GetTokensByRole(targetRole)

			if len(tokens) > 0 {
				title := "User Baru via Google! 🚀"
				body := fmt.Sprintf("User %s baru saja Auto-Register lewat Google Login.", payload.Name)

				// 👇 SIAPKAN DATA NAVIGASI
				// Ingat: Value-nya HARUS String semua
				navData := map[string]string{
					"screen_type":  "USER_DETAIL",                          // Kode halaman
					"user_id":      fmt.Sprintf("%d", createdAdmin.UserID), // ID User yang baru dibuat
					"click_action": "FLUTTER_NOTIFICATION_CLICK",           // (Opsional, standard firebase)
				}

				// Kirim Notif
				utils.SendNotificationToMany(tokens, title, body, navData)
				fmt.Println("✅ Notifikasi Auto-Register dikirim!")
			}
		}()
		// ===============================================
	}
	// === 🔥 END MODIFIKASI 🔥 ===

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

func (s *authService) UpdateFCMToken(adminID int64, token string) error {
	// Bisa tambah validasi disini kalau mau (misal token gak boleh kosong)
	if token == "" {
		return nil // Atau return error, tergantung kebutuhan
	}
	return s.repo.UpdateFCMToken(adminID, token)
}

func (s *authService) GetTokensByRole(role string) ([]string, error) {
	// Panggil Repository
	return s.repo.GetTokensByRole(role)
}
