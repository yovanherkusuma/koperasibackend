package handlers

import (
	"fmt"
	"koperasi_gerai/internal/services"
	"koperasi_gerai/pkg/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service services.AuthService
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type GoogleLoginRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

type updateTokenRequest struct {
	FCMToken string `json:"fcm_token" binding:"required"`
}

func NewAuthHandler(service services.AuthService) *AuthHandler {
	return &AuthHandler{service}
}

func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	var req GoogleLoginRequest

	// 1. Baca JSON yang dikirim Android
	if err := c.ShouldBindJSON(&req); err != nil {
		// utils.ResponseError(c, http.StatusBadRequest, "ID Token tidak boleh kosong")
		// return

		fmt.Println("ERROR BINDING JSON:", err.Error())

		utils.ResponseError(c, http.StatusBadRequest, "ID Token tidak boleh kosong", err.Error())
		return
	}

	// 2. Panggil Service
	resp, err := h.service.LoginAdmin(req.IDToken)
	pesanError := fmt.Sprintf("Token Firebase yang diterima tidak valid atau expired, ID TOKEN : %s", req.IDToken)
	if err != nil {
		// Error biasanya karena Token Google Expired/Palsu
		utils.ResponseError(c, http.StatusUnauthorized, pesanError, err.Error())
		return
	}

	// 3. Sukses
	utils.ResponseSuccess(c, resp, "Login Berhasil")
}

func (h *AuthHandler) UpdateFCMToken(c *gin.Context) {
	// 1. Ambil User ID dari Middleware (Pastikan castingnya aman)
	// Asumsi di Middleware: c.Set("user_id", int(userID))
	userID, exists := c.Get("user_id")
	if !exists {
		utils.ResponseError(c, http.StatusUnauthorized, "Unauthorized", "User ID tidak ditemukan di context")
		return
	}

	// Casting interface{} ke int (sesuaikan tipe data ID kamu, int atau int64)
	adminID, ok := userID.(int64)
	if !ok {
		// Fallback jika middleware menyimpannya sebagai float64 (biasa dr JWT JSON)
		if val, okFloat := userID.(int64); okFloat {
			adminID = int64(val)
		} else {
			utils.ResponseError(c, http.StatusInternalServerError, "Error", "Invalid user ID type")
			return
		}
	}

	// 2. Bind JSON Body
	var req updateTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}

	// 3. Panggil Service
	fmt.Println("userID : ", adminID)
	err := h.service.UpdateFCMToken(adminID, req.FCMToken)
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, "Gagal update token", err.Error())
		return
	}

	// 4. Sukses
	utils.ResponseSuccess(c, nil, "Token FCM berhasil disimpan")
}

// Endpoint: POST /api/v1/admin/test-notification
func (h *AuthHandler) SendTestNotification(c *gin.Context) {
	targetRole := "auditor"

	// 1. Panggil Service (yang otomatis manggil Repo)
	tokens, err := h.service.GetTokensByRole(targetRole)
	if err != nil {
		utils.ResponseError(c, 500, "Error DB", err.Error())
		return
	}

	if len(tokens) == 0 {
		utils.ResponseError(c, 404, "No Device Found", "Belum ada admin yang login/setor token.")
		return
	}

	// 2. Kirim Notif (Pakai Utils)
	go func() {
		err := utils.SendNotificationToMany(tokens, "Tes Masuk!", "Halo Admin, sistem notifikasi sudah berjalan lancar.", nil)
		if err != nil {
			fmt.Printf("Error kirim FCM: %v\n", err)
		}
	}()

	utils.ResponseSuccess(c, nil, "Notifikasi sedang dikirim...")
}
