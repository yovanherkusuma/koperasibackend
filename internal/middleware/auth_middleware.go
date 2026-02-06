package middleware

import (
	"database/sql"
	"fmt"
	"koperasi_gerai/pkg/utils"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware: Memastikan User login & Token valid
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Ambil Header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.ResponseError(c, http.StatusUnauthorized, "Harus mempunyai Bearer Token", "Authorization header is required")
			c.Abort()
			return
		}

		// 2. Cek Format "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.ResponseError(c, http.StatusUnauthorized, "Token yang diterima tidak valid", "Invalid token format")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 3. VALIDASI TOKEN (SESUAIKAN DENGAN UTILS BARU)
		// Fungsi ini ada di pkg/utils/jwt.go yang kita buat tadi
		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			// Token expired atau signature salah
			utils.ResponseError(c, http.StatusUnauthorized, "Token yang diterima tidak valid atau sudah expired", "Invalid or expired token")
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

func DynamicRBAC(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. AMBIL ROLE
		userRole := c.GetString("role")

		if userRole == "" {
			utils.ResponseError(c, http.StatusUnauthorized, "Akses Ditolak", "Role tidak terdeteksi dalam token")
			c.Abort()
			return
		}

		// 2. AMBIL PATH & METHOD
		currentPath := c.FullPath()
		currentMethod := c.Request.Method

		// Skip jika path kosong (biasanya 404)
		if currentPath == "" {
			c.Next()
			return
		}

		// 3. CEK KE DATABASE (RAW SQL) ⚡
		// Kita hitung apakah ada baris yang cocok di tabel admin_permission
		query := `
			SELECT COUNT(*) 
			FROM admin_permission 
			WHERE role = ? AND path = ? AND method = ?
		`

		var exists int
		// QueryRow digunakan karena kita hanya mengharapkan 1 hasil (angka count)
		err := db.QueryRow(query, userRole, currentPath, currentMethod).Scan(&exists)

		if err != nil {
			log.Printf("⚠️ RBAC Database Error: %v", err)
			utils.ResponseError(c, http.StatusInternalServerError, "Terjadi Kesalahan Server", "Gagal mengecek izin akses")
			c.Abort()
			return
		}

		// 4. PUTUSAN HAKIM
		if exists > 0 {
			// ✅ BOLEH LEWAT
			c.Next()
		} else {
			// ⛔ DITOLAK
			// Fix format string disini (pakai %s)
			pesanError := fmt.Sprintf("Role '%s' tidak diizinkan mengakses endpoint ini.", userRole)

			utils.ResponseError(c, http.StatusForbidden, "Akses Dilarang", pesanError)
			c.Abort()
			return
		}
	}
}
