// package utils

// import (
// 	"context"
// 	"errors"

// 	"google.golang.org/api/idtoken"
// )

// // PENTING: Client ID ini harus SAMA dengan 'Web Client ID' di Google Cloud Console Firebase Anda
// const GOOGLE_CLIENT_ID = "321958094943-8baa7gq9qio9adaq471pabhh7cla3imi.apps.googleusercontent.com"

// type GooglePayload struct {
// 	Email   string
// 	Name    string
// 	Picture string
// }

// func ValidateGoogleToken(tokenString string) (*GooglePayload, error) {
// 	// === TAMBAHAN KHUSUS TESTING (Start) ===
// 	// Kalau tokennya string ini, kita anggap sukses pura-pura
// 	if tokenString == "TOKEN_RAHASIA_POSTMAN" {
// 		return &GooglePayload{
// 			Email:   "tester_postman@gmail.com",
// 			Name:    "Mr. Tester Postman",
// 			Picture: "https://dummyimage.com/profile.png",
// 		}, nil
// 	}
// 	// === TAMBAHAN KHUSUS TESTING (End) ===

// 	// Fungsi idtoken.Validate akan menembak server Google untuk verifikasi
// 	payload, err := idtoken.Validate(context.Background(), tokenString, GOOGLE_CLIENT_ID)
// 	if err != nil {
// 		return nil, errors.New("token google tidak valid")
// 	}

// 	// Ambil data user dari dalam token
// 	email, _ := payload.Claims["email"].(string)
// 	name, _ := payload.Claims["name"].(string)
// 	picture, _ := payload.Claims["picture"].(string)

// 	return &GooglePayload{
// 		Email:   email,
// 		Name:    name,
// 		Picture: picture,
// 	}, nil
// }

package utils

import (
	"context"
	"errors"
	"log"

	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"
)

// Struct tetap sama
type GooglePayload struct {
	Email   string
	Name    string
	Picture string
	UID     string // Tambahan: UID dari Firebase
}

// Fungsi Validasi BARU (Pakai Firebase)
func ValidateGoogleToken(idToken string) (*GooglePayload, error) {
	// === 1. JALAN TIKUS BUAT POSTMAN (Start) ===
	if idToken == "TOKEN_RAHASIA_XIXIXIX" {
		return &GooglePayload{
			Email:   "tester_postman@gmail.com",
			Name:    "Mr. Tester Postman",
			Picture: "https://dummy.com/pic.png",
			UID:     "uid_palsu_12345", // UID Dummy
		}, nil
	}
	// === JALAN TIKUS (End) ===
	ctx := context.Background()

	// 1. Inisialisasi App Firebase (Pastikan path file JSON benar)
	opt := option.WithAuthCredentialsFile(option.ServiceAccount, "serviceAccountKey.json")
	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		log.Printf("error initializing app: %v\n", err)
		return nil, errors.New("gagal koneksi ke firebase")
	}

	// 2. Ambil Client Auth
	client, err := app.Auth(ctx)
	if err != nil {
		return nil, errors.New("gagal inisialisasi auth client")
	}

	// 3. VERIFIKASI TOKEN (Intinya disini)
	token, err := client.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, errors.New("token firebase tidak valid atau expired")
	}

	// 4. Ambil Data User
	claims := token.Claims
	email, _ := claims["email"].(string)
	name, _ := claims["name"].(string)
	picture, _ := claims["picture"].(string)
	uid := token.UID

	return &GooglePayload{
		Email:   email,
		Name:    name,
		Picture: picture,
		UID:     uid,
	}, nil
}
