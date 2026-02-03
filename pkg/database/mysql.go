package database

import (
	"database/sql" // 1. Pakai library standar ini
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql" // 2. Driver Wajib (underscore _ artinya init only)
)

// 3. Return type berubah dari *gorm.DB menjadi *sql.DB
func ConnectDB() (*sql.DB, error) {
	// --- Konfigurasi (Sama seperti sebelumnya) ---
	dbUser := "yovan"
	dbPass := "yovan123"
	dbHost := "127.0.0.1"
	dbPort := "3306"
	dbName := "koperasi_gerai"

	// --- Buat DSN (Sama persis) ---
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPass, dbHost, dbPort, dbName,
	)

	// 4. BUKA KONEKSI (Bedanya disini)
	// Kalau GORM pake gorm.Open, ini pake sql.Open
	// Parameter pertama "mysql" adalah nama driver yang kita import tadi
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Error creating connection object: " + err.Error())
		return nil, err
	}

	// 5. PENTING: Lakukan PING
	// sql.Open itu sifatnya "lazy" (cuma nyiapin struct).
	// Kita harus Ping untuk memastikan username/password benar dan server hidup.
	if err := db.Ping(); err != nil {
		log.Fatal("Failed to connect to database (Ping Failed): " + err.Error())
		return nil, err
	}

	// 6. Setting Connection Pool
	// Di Raw SQL, variable 'db' sudah langsung punya method ini.
	// Tidak perlu panggil db.DB() lagi kayak di GORM.
	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(100)
	db.SetConnMaxLifetime(time.Hour)

	log.Println("Database Connected Successfully via Raw SQL!")
	return db, nil
}
