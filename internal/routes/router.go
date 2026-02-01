package routes

import (
	"koperasi_gerai/internal/handlers"
	"koperasi_gerai/internal/middleware"
	"koperasi_gerai/internal/repository"
	"time"

	"koperasi_gerai/pkg/logger"

	ginzap "github.com/gin-contrib/zap"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Struct untuk menampung semua dependency yang dibutuhkan Router
// Agar parameternya tidak kepanjangan di function
type RouteConfig struct {
	App         *gin.Engine
	DB          *gorm.DB
	AuthHandler *handlers.AuthHandler
	UserHandler *handlers.UserHandler
}

func SetupRoutes(cfg RouteConfig) {
	r := cfg.App
	db := cfg.DB

	// 1. Setup Repositories untuk Middleware (Logger butuh ini)
	// Kita init repo di sini atau terima dari main, tapi init di sini jg oke buat middleware spesifik
	adminRepo := repository.NewAdminRepository(db)
	logRepo := repository.NewLogRepository(db)

	// logger.Log adalah variabel global yang kita buat tadi
	r.Use(ginzap.Ginzap(logger.Log, time.RFC3339, true))

	// Recovery (agar server gak mati kalau ada panic) juga pakai Zap
	r.Use(ginzap.RecoveryWithZap(logger.Log, true))

	// 2. Setup Group API
	// 2. Pasang Custom RBAC Middleware (Cek Database Permission)
	api := cfg.App.Group("/api/v1")
	{
		// === PUBLIC ROUTES ===
		auth := api.Group("/auth")
		{
			auth.POST("/login", cfg.AuthHandler.GoogleLogin)
			// auth.POST("/refresh", cfg.AuthHandler.Refresh)
			auth.GET("/verify-instant", cfg.UserHandler.VerifyViaWhatsAppLink)
		}

		// === PROTECTED ROUTES ===
		protected := api.Group("/")

		// Pasang Middleware

		// Pasang Auth Middleware (Cek Token Valid & Ambil Role)
		protected.Use(middleware.AuthMiddleware())
		// Pasang Activity Logger Middleware
		protected.Use(middleware.ActivityLogger(logRepo, adminRepo))
		// Pasang Custom RBAC Middleware (Cek Database Permission)
		// protected.Use(middleware.DynamicRBAC(c.DB))

		{
			// User Routes
			protected.GET("/users", cfg.UserHandler.GetAllUsers)
			protected.GET("/users/search", cfg.UserHandler.SearchUsers)
			protected.GET("/users/unverified", cfg.UserHandler.GetUnverified)
			protected.POST("/users/verify", cfg.UserHandler.VerifyUser)
			protected.GET("/dashboard/stats", cfg.UserHandler.GetDashboardStats)
			protected.GET("/userscreen", cfg.UserHandler.GetDashboardStats)
			protected.PATCH("/users/:id/verify", cfg.UserHandler.VerifyUser)
			// Nanti tambah route lain di sini (misal Payment, Orders)
			// protected.GET("/payments", c.PaymentHandler.GetPayments)
		}
	}
}
