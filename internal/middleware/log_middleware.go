package middleware

import (
	"fmt"
	"koperasi_gerai/internal/models"
	"koperasi_gerai/internal/repository"

	"github.com/gin-gonic/gin"
)

// Middleware butuh akses ke Repository
func ActivityLogger(logRepo repository.LogRepository, adminRepo repository.AdminRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Proses request sampai selesai
		c.Next()

		// 2. Ambil data dasar dari request
		method := c.Request.Method
		endpoint := c.Request.URL.Path
		clientIP := c.ClientIP()
		status := c.Writer.Status()

		// 3. Ambil Admin ID dari Context (diset oleh AuthMiddleware)
		var adminID int
		if val, exists := c.Get("admin_id"); exists {
			if id, ok := val.(int); ok {
				adminID = id
			}
		}

		// 4. Jalankan pencatatan di Goroutine (Async) biar user gak nunggu
		go func(aid int, mthd, path, ip string, stat int) {
			// A. Cari Data Lengkap Admin (untuk isi kolom name, google_uid, role)
			// Default value jika admin tidak ketemu (misal guest)
			var gUid, name, role string

			if aid != 0 {
				adminData, err := adminRepo.FindByID(aid)
				if err == nil {
					gUid = adminData.GoogleUID
					name = adminData.Name
					role = adminData.Role
				}
			}

			// B. Buat Deskripsi Otomatis
			desc := fmt.Sprintf("Admin %s (%s) mengakses %s dengan status %d", name, role, path, stat)

			// C. Buat Object Log sesuai struct baru
			newLog := models.AdminLogPermission{
				AdminID:               aid,
				GoogleUID:             gUid,
				Name:                  name,
				Role:                  role,
				HitMethod:             mthd,
				HitEndpoint:           path,
				IP:                    ip,
				DescriptionPermission: desc,
			}

			// D. Simpan
			_ = logRepo.SaveLog(&newLog)

		}(adminID, method, endpoint, clientIP, status)
	}
}
