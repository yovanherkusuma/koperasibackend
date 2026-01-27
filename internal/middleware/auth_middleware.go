package middleware

import (
	"koperasi_gerai/internal/models"
	"koperasi_gerai/pkg/utils" // Sesuaikan nama module Anda
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Ambil Header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			return
		}

		// 2. Cek Format "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
			return
		}

		tokenString := parts[1]

		// 3. Validasi & Decrypt Token (Pakai fungsi utils yang baru kita buat)
		payload, err := utils.ValidateTokenAndGetData(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}

		// 4. Simpan info user ke Context
		// Agar di handler nanti kita tahu siapa yang request
		c.Set("admin_id", payload.AdminID)
		c.Set("role", payload.Role)

		// 5. Lanjut ke Handler berikutnya
		c.Next()
	}
}

func DynamicRBAC(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. AMBIL ROLE (Pastikan AuthMiddleware sudah jalan duluan)
		userRole := c.GetString("role")
		if userRole == "" {
			utils.ResponseError(c, http.StatusUnauthorized, "Role tidak terdeteksi")
			c.Abort()
			return
		}

		// 2. AMBIL PATH & METHOD
		// PENTING: Gunakan c.FullPath() agar mendeteksi pattern dynamic
		// Misal request ke "/users/123", FullPath akan dapat "/users/:id"
		// Ini biar cocok sama yang disimpan di DB.
		currentPath := c.FullPath()
		currentMethod := c.Request.Method

		// Jika path kosong (404), skip permission check biar handler 404 yg handle
		if currentPath == "" {
			c.Next()
			return
		}

		// 3. CEK KE DATABASE (The "Custom Casbin" Logic)
		var exists int64
		err := db.Model(&models.AdminPermission{}).
			Where("role = ? AND path = ? AND method = ?", userRole, currentPath, currentMethod).
			Count(&exists).Error

		if err != nil {
			log.Fatal("Error bang", err)
			utils.ResponseError(c, http.StatusInternalServerError, "Gagal mengecek izin akses")
			c.Abort()
			return
		}

		// 4. PUTUSAN HAKIM
		if exists > 0 {
			// BOLEH LEWAT
			c.Next()
		} else {
			// DITOLAK
			utils.ResponseError(c, http.StatusForbidden, "Anda tidak memiliki akses ke endpoint ini ("+currentMethod+" "+currentPath+")")
			c.Abort() // Stop, jangan lanjut ke Handler
			return
		}
	}
}
