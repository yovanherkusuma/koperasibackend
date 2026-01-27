package firebase

import (
	"context"
	"log"

	firebase "firebase.google.com/go"
	"firebase.google.com/go/auth"
	"google.golang.org/api/option"
)

// SetupFirebase menginisialisasi app dan mengembalikan Auth Client
func SetupFirebase() (*auth.Client, error) {
	// Ganti path ini dengan lokasi file JSON Service Account Firebase Anda
	// Pastikan file ini ada di folder root project atau path yang benar
	serviceAccountKeyPath := "serviceAccountKey.json"

	opt := option.WithCredentialsFile(serviceAccountKeyPath)

	// Init App
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		return nil, err
	}

	// Init Auth Client
	client, err := app.Auth(context.Background())
	if err != nil {
		return nil, err
	}

	log.Println("🔥 Firebase Auth Client Initialized!")
	return client, nil
}
