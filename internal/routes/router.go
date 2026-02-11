package routes

import (
	"database/sql"
	"koperasi_gerai/internal/handlers"
	"koperasi_gerai/internal/middleware"
	"koperasi_gerai/internal/repository"

	"github.com/gin-gonic/gin"
)

// Struct untuk menampung semua dependency yang dibutuhkan Router
// Agar parameternya tidak kepanjangan di function
type RouteConfig struct {
	App                     *gin.Engine
	DB                      *sql.DB
	AuthHandler             *handlers.AuthHandler
	UserHandler             *handlers.UserHandler
	AdminDeviceTokenHandler *handlers.AdminDeviceTokenHandler
}

func SetupRoutes(cfg RouteConfig) {
	// r := cfg.App
	db := cfg.DB

	// 1. Setup Repositories untuk Middleware (Logger butuh ini)
	// Kita init repo di sini atau terima dari main, tapi init di sini jg oke buat middleware spesifik
	adminRepo := repository.NewAdminRepository(db)
	logRepo := repository.NewLogRepository(db)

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
		protected.Use(middleware.DynamicRBAC(db))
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
			protected.GET("/users/:id", cfg.UserHandler.FindUserByID)
			protected.PATCH("/users/:id/verify", cfg.UserHandler.VerifyUser)
			// Nanti tambah route lain di sini (misal Payment, Orders)
			// protected.GET("/payments", c.PaymentHandler.GetPayments)
			protected.POST("/admin/device-token", cfg.AuthHandler.UpdateFCMToken)
			protected.POST("/admin/test-notification", cfg.AuthHandler.SendTestNotification)
		}
	}
}
