package services

import (
	"context"
	"errors"
	"fmt"
	"koperasi_gerai/internal/models"
	"koperasi_gerai/internal/repository"
	"koperasi_gerai/pkg/utils"

	"firebase.google.com/go/auth"
	"gorm.io/gorm"
)

type AuthService interface {
	LoginAdmin(ctx context.Context, idToken string, ip, userAgent string) (*utils.TokenPair, *models.Admin, error)
	// Method baru untuk refresh
	RefreshToken(oldRefreshToken string) (*utils.TokenPair, error)
}

type authService struct {
	repo         repository.AdminRepository
	firebaseAuth *auth.Client
}

func NewAuthService(repo repository.AdminRepository, fbAuth *auth.Client) AuthService {
	return &authService{repo, fbAuth}
}

func (s *authService) LoginAdmin(ctx context.Context, idToken string, ip, userAgent string) (*utils.TokenPair, *models.Admin, error) {
	// 1. Verifikasi Token ke Firebase
	token, err := s.firebaseAuth.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, nil, errors.New("invalid firebase token")
	}

	uid := token.UID
	claims := token.Claims

	// 2. Cek apakah Admin sudah ada di DB?
	admin, err := s.repo.FindByGoogleUID(uid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Auto Register
			admin, err = s.registerNewGoogleAdmin(uid, claims)
			if err != nil {
				return nil, nil, err
			}
		} else {
			return nil, nil, err
		}
	}

	// 4. Jika user sudah ada, cek status aktif
	if !admin.IsActive {
		return nil, nil, errors.New("akun anda dinonaktifkan")
	}

	tokens, err := utils.GenerateTokenPair(admin.ID, admin.Role)
	if err != nil {
		return nil, nil, errors.New("gagal generate token")
	}

	// 3. SIMPAN Refresh Token ke Database (PENTING!)
	if err := s.repo.UpdateRefreshToken(admin.ID, tokens.RefreshToken); err != nil {
		return nil, nil, errors.New("gagal menyimpan session")
	}

	// === 5. (BARU) CATAT LOG LOGIN ===
	// Kita gunakan Goroutine agar proses login terasa cepat (Non-blocking)
	go func() {
		logEntry := models.AdminLogLogin{
			AdminID:   admin.ID,
			IPAddress: ip,        // Dari parameter function
			UserAgent: userAgent, // Dari parameter function
			// CreatedAt akan otomatis diisi GORM
		}

		if err := s.repo.CreateLoginLog(&logEntry); err != nil {
			// Jika gagal log, cukup print error di console server saja.
			// Jangan gagalkan login user hanya karena log error.
			fmt.Printf("⚠️ Gagal mencatat Admin Login Log: %v\n", err)
		}
	}()
	// =================================

	return tokens, admin, nil
}

// === NEW: METHOD REFRESH TOKEN ===
func (s *authService) RefreshToken(oldRefreshToken string) (*utils.TokenPair, error) {
	// 1. Validasi & Decrypt
	// Sekarang kita dapat payload isinya ID dan Role (sudah didecrypt)
	// Kita pakai variabel '_' karena logic validasi DB ada di bawah
	_, err := utils.ValidateTokenAndGetData(oldRefreshToken)

	if err != nil {
		return nil, errors.New("token invalid/corrupt")
	}

	// 2. Cek DB (Logic sama seperti sebelumnya)
	admin, err := s.repo.FindByRefreshToken(oldRefreshToken)
	if err != nil {
		return nil, errors.New("session expired")
	}

	// 3. Generate Baru (Otomatis ter-encrypt karena fungsi utils sudah diupdate)
	// User dapat Refresh Token baru juga (supaya session diperpanjang terus)
	newTokens, err := utils.GenerateTokenPair(admin.ID, admin.Role)
	if err != nil {
		return nil, errors.New("gagal generate token baru")
	}

	// 4. Update Database dengan Refresh Token yang baru
	if err := s.repo.UpdateRefreshToken(admin.ID, newTokens.RefreshToken); err != nil {
		return nil, errors.New("gagal update session")
	}

	return newTokens, nil
}

// Fungsi helper private untuk Auto Register
func (s *authService) registerNewGoogleAdmin(uid string, claims map[string]interface{}) (*models.Admin, error) {
	// Ambil data dari Google Token (Type Assertion)
	email, _ := claims["email"].(string)
	name, _ := claims["name"].(string)
	picture, _ := claims["picture"].(string) // Opsional jika mau simpan foto

	// TENTUKAN ROLE DEFAULT
	defaultRole := "auditor"

	// Siapkan object User (Parent)
	newUser := &models.User{
		GoogleUID:      uid,
		Email:          email,
		Name:           name,
		ProfilePicture: picture, // Pastikan di struct User ada field ini (atau hapus baris ini)
		IsVerified:     "none",  // Auto verified karena via Google
		// Role:           "admin", // Flag penanda di tabel user
	}

	// Siapkan object Admin
	newAdmin := &models.Admin{
		GoogleUID: uid,
		Email:     email,
		Name:      name,
		Role:      defaultRole,
		IsActive:  true,
	}

	// Simpan ke DB (User + Admin)
	if err := s.repo.CreateAdminWithUser(newAdmin, newUser); err != nil {
		return nil, errors.New("gagal auto-register: " + err.Error())
	}
	// 1. Tentukan URL Gambar KTP
	// Asumsi user mengupload gambar dan path-nya tersimpan di DB
	// Jika user Google Login biasanya pakai Picture URL dari Google
	imgURL := ""
	if newUser.KTPPicture != nil {
		imgURL = *newUser.KTPPicture
	}
	// Link Verifikasi (Sesuaikan IP)
	verifyLink := fmt.Sprintf("http://103.127.137.20:8080/api/v1/auth/verify-instant?id=%d&secret=rahasia-admin", newUser.ID)

	// 2. Siapkan Pesan
	msg := fmt.Sprintf(
		"🔥 *USER BARU (WABLAS)*\n\n"+
			"Nama: %s\nEmail: %s\n\n"+
			"Klik link ini untuk verifikasi:\n%s",
		newUser.Name, newUser.Email, verifyLink,
	)

	// 3. PANGGIL WABLAS
	// Jika imgURL kosong (""), Wablas akan kirim teks saja.
	// Jika ada isinya, Wablas kirim Gambar + Caption
	utils.SendWablas(msg, imgURL)
	// ==============================

	// Manual Assign Role untuk response JSON (karena Create tidak otomatis preload/return relasi)

	return newAdmin, nil
}
