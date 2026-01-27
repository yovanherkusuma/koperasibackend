package utils

import (
	"log"

	"gopkg.in/gomail.v2"
)

// CONFIG SMTP (Nanti pindahkan ke .env biar aman)
const (
	SMTP_HOST  = "smtp.gmail.com"
	SMTP_PORT  = 587
	SMTP_EMAIL = "yovan211ix5@gmail.com"
	SMTP_PASS  = "iyzi bqix fato gmis"
)

func SendEmail(to string, subject string, body string) error {
	m := gomail.NewMessage()

	// 1. Set Header
	m.SetAddressHeader("From", SMTP_EMAIL, "Koperasi Gerai")
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)

	// 2. Set Body (Bisa HTML)
	// Kita pakai text/html supaya bisa bold/styling kalau mau
	m.SetBody("text/html", body)

	// 3. Setup Dialer (Penghubung ke Server Google)
	d := gomail.NewDialer(SMTP_HOST, SMTP_PORT, SMTP_EMAIL, SMTP_PASS)

	// 4. Kirim!
	if err := d.DialAndSend(m); err != nil {
		log.Printf("❌ Gagal mengirim email ke %s: %v", to, err)
		return err
	}

	log.Printf("✅ Email berhasil dikirim ke: %s", to)
	return nil
}
