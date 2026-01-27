package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	// "gorm.io/gorm/logger"
)

func ConnectDB() (*gorm.DB, error) {
	// 1. Konfigurasi Database
	// Sesuaikan dengan kredensial VPS / Local Anda
	dbUser := "yovan"
	dbPass := "yovan123"  // GANTI INI
	dbHost := "127.0.0.1" // Jika di VPS yang sama, pakai localhost/127.0.0.1
	dbPort := "3306"
	dbName := "koperasi_gerai"

	// 2. Buat DSN (Data Source Name)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPass, dbHost, dbPort, dbName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		// Pakai Logger Default, set ke Info biar query SQL tetap kelihatan (opsional)
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("Failed to connect to database: " + err.Error())
	}

	// 5. Setting Connection Pool (Penting buat Production biar gak 'Too many connections')
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("Failed to connect to database: " + err.Error())
	}

	// Set Max Idle (Koneksi nganggur yang ditahan)
	sqlDB.SetMaxIdleConns(10)
	// Set Max Open (Maksimal koneksi terbuka sekaligus)
	sqlDB.SetMaxOpenConns(100)
	// Set Max Lifetime (Berapa lama koneksi boleh hidup sebelum direfresh)
	sqlDB.SetConnMaxLifetime(time.Hour)

	fmt.Println("🚀 Database Connected Successfully!")
	return db, nil
}
