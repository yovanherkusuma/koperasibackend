package utils

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// KUNCI RAHASIA (Sebaiknya taruh di .env, jangan hardcode di production)
var jwtSecret = []byte(getSecretKey())

// Struct Custom Claims (Data yang disisipkan di dalam token)
type Claims struct {
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// === FUNGSI UTAMA: MEMBUAT TOKEN ===
func GenerateJWT(userID int64, Name string, Email string, Role string) (string, error) {
	// 1. Tentukan Durasi Token (Access Token biasanya singkat, misal 1 Jam)
	expirationTime := time.Now().Add(1 * time.Hour)

	// 2. Siapkan Claims (Isi Token)
	claims := &Claims{
		UserID: userID,
		Name:   Name,
		Email:  Email,
		Role:   Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// 3. Buat Token dengan algoritma HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 4. Tanda tangani token dengan Secret Key
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// === FUNGSI TAMBAHAN: VALIDASI TOKEN (Untuk Middleware nanti) ===
func ValidateToken(tokenString string) (*Claims, error) {
	// Parse token
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Pastikan algoritma signing sesuai (HMAC)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	// Cek apakah token valid dan ambil datanya
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

// Helper untuk ambil secret dari environment variable
func getSecretKey() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "rahasia_default_koperasi_gerai" // Fallback buat development aja
	}
	return secret
}
