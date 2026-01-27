package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Struct Payload untuk Wablas V2
type WablasPayloadV1 struct {
	Phone   string `json:"phone"`
	Message string `json:"message"`
	Image   string `json:"image,omitempty"` // Opsional
}

// type WablasRequest struct {
// 	Data []WablasPayload `json:"data"`
// }

func SendWablas(message string, imageURL string) {
	// === TAMBAHKAN KODE DEBUG INI ===
	dir, _ := os.Getwd()
	fmt.Println("📍 Go sedang berjalan di folder:", dir)

	// Cek apakah file .env benar-benar terlihat oleh Go
	if _, err := os.Stat(".env"); os.IsNotExist(err) {
		fmt.Println("❌ File .env TIDAK DITEMUKAN di folder tersebut!")
	} else {
		fmt.Println("✅ File .env DITEMUKAN!")
	}
	// ================================
	// GANTI DENGAN DATA WABLAS ANDA
	domain := os.Getenv("WABLAS_DOMAIN")
	token := os.Getenv("WABLAS_TOKEN")
	adminPhone := os.Getenv("WABLAS_ADMIN_PHONE")
	// Gunakan Goroutine (Async)
	go func() {
		// 1. Tentukan URL API
		apiURL := fmt.Sprintf("%s/api/send-message", domain)

		// 2. Siapkan Payload
		// Wablas butuh array of objects di dalam field "data"
		payload := WablasPayloadV1{
			Phone:   adminPhone,
			Message: message,
		}

		// Jika ada gambar, ubah type jadi image
		if imageURL != "" {
			payload.Image = imageURL
		}

		jsonValue, _ := json.Marshal(payload)
		req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonValue))
		if err != nil {
			fmt.Println("❌ Error create Wablas req:", err)
			return
		}

		req.Header.Set("Authorization", token)
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{Timeout: 15 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			fmt.Println("❌ Gagal connect Wablas:", err)
			return
		}
		defer resp.Body.Close()

		// 4. Cek Response
		bodyBytes, _ := io.ReadAll(resp.Body)
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			fmt.Println("✅ Notifikasi Wablas (V1) Terkirim!")
		} else {
			// Print error detail biar tau kenapa
			fmt.Printf("⚠️ Wablas Gagal! Status: %d\nResponse: %s\n", resp.StatusCode, string(bodyBytes))
		}
	}()
}
