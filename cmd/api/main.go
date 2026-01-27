package main

import (
	"koperasi_gerai/internal/handlers"
	"koperasi_gerai/internal/repository"
	"koperasi_gerai/internal/routes"
	"koperasi_gerai/internal/services"
	"koperasi_gerai/pkg/database"
	myFirebase "koperasi_gerai/pkg/firebase"
	"koperasi_gerai/pkg/logger"
	"log" // Asumsi Anda buat file config DB connection
	"time"

	"github.com/gin-contrib/cors"
	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Init Logger paling pertama
	logger.InitLogger()
	// Pastikan logger di-flush (disimpan) sebelum aplikasi mati
	defer logger.Log.Sync()

	logger.Log.Info("🚀 Memulai Server...")

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file", err)
	}

	// 1. Setup Database
	db, err := database.ConnectDB() // Asumsi Anda punya helper ini atau koneksi manual
	if err != nil {
		log.Fatal("Gagal connect DB:", err)
	}

	// 3. Init Layers (Dependency Injection)
	firebaseAuth, err := myFirebase.SetupFirebase()
	if err != nil {
		log.Fatal("Gagal init Firebase:", err)
	}

	// -- Repositories
	adminRepo := repository.NewAdminRepository(db)
	userRepo := repository.NewUserRepository(db)

	// -- Services
	authService := services.NewAuthService(adminRepo, firebaseAuth /* + firebase auth */)
	userService := services.NewUserService(userRepo)

	// -- Handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)

	// 4. Init Gin
	r := gin.New()

	r.Use(ginzap.Ginzap(logger.Log, time.RFC3339, true))
	r.Use(ginzap.RecoveryWithZap(logger.Log, true))

	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true, // Penting: Izinkan semua origin
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 5. PANGGIL ROUTER (Ini yang bikin rapi)
	routes.SetupRoutes(routes.RouteConfig{
		App:         r,
		DB:          db,
		AuthHandler: authHandler,
		UserHandler: userHandler,
	})

	// 6. Jalankan Server
	log.Println("Server running on port 8080")
	r.Run(":8080")
}
