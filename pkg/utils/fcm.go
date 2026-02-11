package utils

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

// SendNotificationToMany mengirim notif ke BANYAK device sekaligus (Multicast)
func SendNotificationToMany(tokens []string, title, body string, data map[string]string) error {
	if len(tokens) == 0 {
		return fmt.Errorf("token list is empty")
	}

	// 1. Load File Service Account (Pastikan path-nya benar!)
	// Sesuaikan path ini dengan struktur foldermu
	serviceAccountKeyFilePath, _ := filepath.Abs("./serviceAccountKey.json")
	opt := option.WithCredentialsFile(serviceAccountKeyFilePath)

	// 2. Init Firebase App
	config := &firebase.Config{
		ProjectID: "my-report-app-20e42", // Contoh: "koperasi-gerai-f4b3d"
	}

	// Masukkan variable 'config' sebagai parameter kedua (jangan nil)
	app, err := firebase.NewApp(context.Background(), config, opt)
	if err != nil {
		return fmt.Errorf("error initializing app: %v", err)
	}

	// 3. Init Messaging Client
	client, err := app.Messaging(context.Background())
	if err != nil {
		return fmt.Errorf("error getting messaging client: %v", err)
	}

	// 4. Siapkan Pesan (Multicast)
	message := &messaging.MulticastMessage{
		Tokens: tokens, // List token tujuan
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		// Opsional: Data tambahan (payload) biar bisa diklik di HP
		Data: data,
	}

	// 5. KIRIM! 🚀
	br, err := client.SendEachForMulticast(context.Background(), message)
	if err != nil {
		return err
	}

	// 6. Log Hasilnya
	if br.FailureCount > 0 {
		log.Printf("⚠️ %d messages failed to send out of %d", br.FailureCount, len(tokens))

		// Loop setiap response untuk melihat error detailnya
		for idx, resp := range br.Responses {
			if !resp.Success {
				// Tips: Urutan response SAMA PERSIS dengan urutan tokens input.
				// Jadi kita bisa tahu token mana yang gagal pakai index (idx).
				failedToken := tokens[idx]
				errMsg := resp.Error.Error()

				log.Printf("❌ Gagal kirim ke token (index %d): %v\n   Penyebab: %s", idx, failedToken, errMsg)
			}
		}
	} else {
		log.Printf("✅ Success sending notification to %d devices", len(tokens))
	}

	return nil
}
