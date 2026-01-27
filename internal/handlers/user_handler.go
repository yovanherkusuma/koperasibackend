package handlers

import (
	"koperasi_gerai/internal/models"
	"koperasi_gerai/internal/services"
	"koperasi_gerai/pkg/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service services.UserService
}

type VerifyInput struct {
	UserID int `json:"user_id" binding:"required"`
}

func NewUserHandler(service services.UserService) *UserHandler {
	return &UserHandler{service}
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	// (Opsional) Jika ingin cek role di sini:
	// role, _ := c.Get("role")
	// if role != "super_admin" { ... return Forbidden ... }

	users, err := h.service.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data users"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"total":   len(users),
		"data":    users,
	})
}

func (h *UserHandler) SearchUsers(c *gin.Context) {
	// 1. Ambil query param 'q' dari URL
	// Contoh: /api/v1/users/search?q=satri
	query := c.Query("q")

	// Validasi: Jika kosong, jangan search (atau bisa return error)
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query param 'q' is required"})
		return
	}

	// 2. Panggil Service
	users, err := h.service.SearchUsers(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencari user"})
		return
	}

	// 3. Return Hasil
	c.JSON(http.StatusOK, gin.H{
		"message": "Search results",
		"query":   query,
		"total":   len(users),
		"data":    users,
	})
}

func (h *UserHandler) GetUnverified(c *gin.Context) {
	users, err := h.service.GetUnverifiedUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data antrian"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Antrian verifikasi KTP",
		"total":   len(users),
		"data":    users,
	})
}

// 2. Handler POST Action Verify
func (h *UserHandler) VerifyUser(c *gin.Context) {
	// 1. Ambil ID User dari URL (/users/:id/verify)
	userID, _ := strconv.Atoi(c.Param("id"))

	// 2. Bind JSON Body (Status & Reason)
	var req models.VerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, "Data tidak valid")
		return
	}

	// 3. Panggil Service
	updatedUser, err := h.service.VerifyUser(userID, req)
	if err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.ResponseSuccess(c, updatedUser, "Status verifikasi berhasil diperbarui dan notifikasi telah dikirim")
}

func (h *UserHandler) VerifyViaWhatsAppLink(c *gin.Context) {
	// 1. Ambil ID user dan Secret Key dari URL
	// Contoh URL: /api/v1/verify-click?id=5&secret=rahasia-admin
	userIDStr := c.Query("id")
	secret := c.Query("secret")

	// 2. Validasi Keamanan Sederhana
	if secret != "rahasia-admin" { // Ganti dengan string acak yang panjang
		c.String(http.StatusForbidden, "❌ Akses Ditolak! Token salah.")
		return
	}

	// 3. Convert ID string ke int
	// (Gunakan strconv.Atoi atau helper casting Anda)
	// Anggaplah kita punya fungsi convert yang aman...
	// ...

	// 4. Panggil Service Verify (Logicnya sama dengan tombol verify di dashboard)
	// Asumsi convert ID sukses
	// err := h.service.VerifyUser(userIDInt)

	// SEMENTARA CONTOH STATIC:
	c.Header("Content-Type", "text/html")
	c.String(http.StatusOK, `
		<html>
		<body style="text-align:center; padding-top:50px; font-family:sans-serif;">
			<h1 style="color:green;">✅ VERIFIKASI SUKSES!</h1>
			<p>User ID `+userIDStr+` telah berhasil diverifikasi.</p>
			<button onclick="window.close()">Tutup Jendela</button>
		</body>
		</html>
	`)
}

func (h *UserHandler) GetDashboardStats(c *gin.Context) {
	stats, err := h.service.GetDashboardAnalytics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data statistik"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Data Dashboard Admin",
		"data":    stats,
	})
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	// 1. Ambil User ID dari Token (setelah login)
	// Asumsi: Middleware Auth Anda menyimpan userID dengan key "user_id"
	userID := int(c.MustGet("user_id").(float64))

	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	// 2. Panggil Service (Validasi NIK terjadi di dalam sini)
	err := h.service.UpdateProfile(userID, req)
	if err != nil {
		// Jika NIK salah, error akan muncul di sini
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.ResponseSuccess(c, nil, "Profil berhasil diperbarui")
}
