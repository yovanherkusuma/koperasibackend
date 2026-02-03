package middleware

import (
	"koperasi_gerai/internal/models"
	"koperasi_gerai/pkg/utils"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AuthMiddleware: Memastikan User login & Token valid
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Ambil Header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.ResponseError(c, http.StatusUnauthorized, "Authorization header is required")
			c.Abort()
			return
		}

		// 2. Cek Format "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.ResponseError(c, http.StatusUnauthorized, "Invalid token format")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 3. VALIDASI TOKEN (SESUAIKAN DENGAN UTILS BARU)
		// Fungsi ini ada di pkg/utils/jwt.go yang kita buat tadi
		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			// Token expired atau signature salah
			utils.ResponseError(c, http.StatusUnauthorized, "Invalid or expired token")
			c.Abort()
			return
		}

		// 4. SIMPAN INFO KE CONTEXT
		// 'claims' adalah struct yang kita definisikan di jwt.go (UserID & Role)
		c.Set("user_id", claims.UserID)
		c.Set("name", claims.Name)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		// 5. Lanjut
		c.Next()
	}
}

// DynamicRBAC: Cek izin akses ke database (Khusus Admin Dashboard)
// Note: Untuk Android App biasanya cukup AuthMiddleware saja, tidak perlu RBAC sedetail ini.
func DynamicRBAC(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. AMBIL ROLE (Dari AuthMiddleware di atas)
		userRole := c.GetString("role")

		// Safety check: Jika AuthMiddleware belum jalan / token error
		if userRole == "" {
			utils.ResponseError(c, http.StatusUnauthorized, "Role tidak terdeteksi")
			c.Abort()
			return
		}

		// 2. AMBIL PATH & METHOD
		currentPath := c.FullPath()       // Contoh: "/api/v1/users/:id"
		currentMethod := c.Request.Method // Contoh: "GET", "POST"

		// Skip jika path 404/kosong
		if currentPath == "" {
			c.Next()
			return
		}

		// 3. CEK KE DATABASE
		// Pastikan tabel 'admin_permissions' ada di DB
		var exists int64
		err := db.Model(&models.AdminPermission{}).
			Where("role = ? AND path = ? AND method = ?", userRole, currentPath, currentMethod).
			Count(&exists).Error

		if err != nil {
			log.Printf("⚠️ RBAC Error: %v", err)
			utils.ResponseError(c, http.StatusInternalServerError, "Gagal mengecek izin akses")
			c.Abort()
			return
		}

		// 4. PUTUSAN HAKIM
		if exists > 0 {
			// BOLEH LEWAT ✅
			c.Next()
		} else {
			// DITOLAK ⛔
			utils.ResponseError(c, http.StatusForbidden, "Anda tidak memiliki akses ke endpoint ini")
			c.Abort()
			return
		}
	}
}
