package main

import (
	// Import ini jika butuh referensi tipe, tapi di main biasanya implisit
	"fmt"
	"log"
	"time"

	"koperasi_gerai/internal/handlers"
	"koperasi_gerai/internal/repository"
	"koperasi_gerai/internal/routes"
	"koperasi_gerai/internal/services"
	"koperasi_gerai/pkg/database"
	myFirebase "koperasi_gerai/pkg/firebase"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Load Env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file", err)
	}

	// 2. Setup Database (Raw SQL)
	db, err := database.ConnectDB()
	if err != nil {
		log.Fatal("Gagal connect DB:", err)
	}
	// Tips: Pastikan close koneksi saat main berhenti
	defer db.Close()

	// 3. Init Firebase
	firebaseAuth, err := myFirebase.SetupFirebase()
	if err != nil {
		log.Fatal("Gagal init Firebase:", err)
	}

	// 4. Init Layers (Dependency Injection)

	// -- Repositories
	adminRepo := repository.NewAdminRepository(db)
	userRepo := repository.NewUserRepository(db)
	// logRepo := repository.NewLogRepository(db) // Jika Auth butuh catat log

	// -- Services
	// Asumsi NewAuthService butuh LogRepo
	authService := services.NewAuthService(adminRepo, firebaseAuth)
	userService := services.NewUserService(userRepo)

	// -- Handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)

	// 5. Init Gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery()) // Wajib biar aman dari panic
	// r.Use(gin.Logger())   // Wajib biar enak debugging
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{

		Formatter: func(param gin.LogFormatterParams) string {
			var statusColor, methodColor, resetColor string
			if param.IsOutputColor() {
				statusColor = param.StatusCodeColor()
				methodColor = param.MethodColor()
				resetColor = param.ResetColor()
			}

			// Ambil User dari param.Keys
			// Default "GUEST" kalau belum login / route public
			user := "GUEST"
			role := "-"
			if param.Keys != nil {
				if val, ok := param.Keys["name"]; ok {
					user = val.(string) // Casting ke string
				}
				if val, ok := param.Keys["role"]; ok {
					role = val.(string) // Ambil Role disini
				}
			}

			// Format String: Tambahkan variable 'user'
			return fmt.Sprintf("%s %3d %s| %-5v | %10s | %-10s | %-7s |%s %-7s %s %#v| %s\n%s",
				statusColor, param.StatusCode, resetColor,
				param.Latency,
				param.ClientIP,
				user, // Variable User
				role, // Variable Role (Baru) ✨
				methodColor, param.Method, resetColor,
				param.Path,
				param.TimeStamp.Format("2006/01/02 - 15:04:05"),
				param.ErrorMessage,
			)
		},
	}))

	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// -- Admin Device Token
	adminDeviceTokenRepo := repository.NewAdminDeviceTokenRepository(db)
	adminDeviceTokenService := services.NewAdminDeviceTokenService(adminDeviceTokenRepo)
	adminDeviceTokenHandler := handlers.NewAdminDeviceTokenHandler(adminDeviceTokenService)

	// 6. Setup Routes
	routes.SetupRoutes(routes.RouteConfig{
		App:                     r,
		DB:                      db,
		AuthHandler:             authHandler,
		UserHandler:             userHandler,
		AdminDeviceTokenHandler: adminDeviceTokenHandler,
	})

	// 7. Jalankan Server
	log.Println("Server running on port 8080")
	log.Println("Ready to go!!!")
	r.Run(":8080")
}
