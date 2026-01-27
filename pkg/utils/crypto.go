package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

// Kunci AES harus tepat 32 bytes (untuk AES-256)
// SIMPAN INI DI .ENV NANTI! JANGAN SAMPAI HILANG ATAU BERUBAH.
var encryptionKey = []byte("01234567890123456789012345678901")

// Fungsi Encrypt: Mengubah text biasa jadi text acak
func EncryptAES(text string) (string, error) {
	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", err
	}

	plainText := []byte(text)
	// GCM (Galois/Counter Mode) adalah mode standar yang aman
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// Encrypt
	cipherText := aesGCM.Seal(nonce, nonce, plainText, nil)

	// Return sebagai string base64 agar aman dikirim
	return base64.StdEncoding.EncodeToString(cipherText), nil
}

// Fungsi Decrypt: Mengembalikan text acak jadi text biasa
func DecryptAES(cryptoText string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := aesGCM.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, cipherText := data[:nonceSize], data[nonceSize:]

	plainText, err := aesGCM.Open(nil, nonce, cipherText, nil)
	if err != nil {
		return "", err
	}

	return string(plainText), nil
}
