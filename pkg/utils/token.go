package utils

import (
	"encoding/json"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// PERINGATAN: Nanti pindahkan ini ke file .env biar aman!
var jwtSecret = []byte("RAHASIA_DAPUR_KITA_JANGAN_DISEBAR")

// Struct isi token (Payload)
type Claims struct {
	AdminID int    `json:"admin_id"`
	Role    string `json:"role"` // Kita simpan string role (misal "auditor")
	jwt.RegisteredClaims
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// 1. Struct Data Asli (Internal)
type RealPayload struct {
	AdminID int    `json:"aid"` // Nama field disingkat biar hemat size
	Role    string `json:"rol"`
}

// 2. Struct Token JWT (Public)
// Isinya cuma 1 string acak panjang: "Data"
type EncryptedClaims struct {
	Data string `json:"data"`
	jwt.RegisteredClaims
}

// Fungsi generate Access Token (Pendek: 15 Menit)
// & Refresh Token (Panjang: 7 Hari)
func GenerateTokenPair(adminID int, role string) (*TokenPair, error) {
	// // 1. Buat Access Token
	// accessExp := time.Now().Add(15 * time.Minute)
	// accessClaims := &Claims{
	// 	AdminID: adminID,
	// 	Role:    role,
	// 	RegisteredClaims: jwt.RegisteredClaims{
	// 		ExpiresAt: jwt.NewNumericDate(accessExp),
	// 		Issuer:    "my-admin-access",
	// 	},
	// }
	// accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	// accessTokenString, err := accessToken.SignedString(jwtSecret)
	// if err != nil {
	// 	return nil, err
	// }

	// A. Siapkan Payload Asli
	payload := RealPayload{AdminID: adminID, Role: role}

	// B. Ubah ke JSON String
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	// C. ENCRYPT JSON TADI PAKE AES!
	encryptedData, err := EncryptAES(string(jsonPayload))
	if err != nil {
		return nil, err
	}

	// --- 1. Buat Access Token ---
	accessClaims := &EncryptedClaims{
		Data: encryptedData, // Masukkan data terenkripsi
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(120 * time.Minute)),
			Issuer:    "my-admin-access",
		},
	}

	accessToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(jwtSecret)

	// --- 2. Buat Refresh Token ---
	// Refresh token juga di-encrypt biar konsisten
	refreshClaims := &EncryptedClaims{
		Data: encryptedData,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			Issuer:    "my-admin-refresh",
		},
	}
	refreshToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(jwtSecret)

	return &TokenPair{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func ValidateTokenAndGetData(tokenString string) (*RealPayload, error) {
	// 1. Parse JWT Biasa
	claims := &EncryptedClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, jwt.ErrTokenSignatureInvalid
	}

	// 2. DECRYPT ISI "Data"
	decryptedJson, err := DecryptAES(claims.Data)
	if err != nil {
		return nil, err // Gagal decrypt (mungkin key salah atau data rusak)
	}

	// 3. Kembalikan ke struct Asli
	var payload RealPayload
	if err := json.Unmarshal([]byte(decryptedJson), &payload); err != nil {
		return nil, err
	}

	return &payload, nil
}
