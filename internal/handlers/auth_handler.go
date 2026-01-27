package handlers

import (
	"koperasi_gerai/internal/models"
	"koperasi_gerai/internal/services"
	"koperasi_gerai/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthHandler struct {
	service services.AuthService
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func NewAuthHandler(service services.AuthService) *AuthHandler {
	return &AuthHandler{service}
}

// Handler untuk Login Admin
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest

	// Validasi input body
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Ambil data IP dan User Agent (untuk logging)
	clientIP := c.ClientIP()
	userAgent := c.Request.UserAgent()

	// 1. LOG INPUT (Sebelum panggil service)
	// Kita catat ada upaya login dari IP sekian
	logger.Log.Info("Percobaan Login Admin",
		zap.String("ip", clientIP),
		zap.String("user_agent", userAgent),
		// ⚠️ PENTING: Jangan pernah log req.IDToken (Data sensitif!)
	)

	// Panggil Service
	tokens, admin, err := h.service.LoginAdmin(c.Request.Context(), req.IDToken, clientIP, userAgent)
	if err != nil {
		// 2. LOG ERROR (Jika gagal)
		// Kita catat errornya apa, biar gampang debug
		logger.Log.Error("Gagal Login Admin",
			zap.String("ip", clientIP), // IP tetap dicatat untuk track serangan brute force
			zap.Error(err),             // Pesan error asli dari service
		)

		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 3. LOG SUKSES (Jika berhasil)
	// Kita catat SIAPA yang berhasil masuk (Email/ID)
	logger.Log.Info("Login Admin Berhasil",
		zap.String("email", admin.Name), // Asumsi admin punya field Email
		zap.String("admin_id", admin.Role),
		zap.String("ip", clientIP),
	)

	// Response JSON Lengkap
	c.JSON(http.StatusOK, gin.H{
		"message":       "Login successful",
		"access_token":  tokens.AccessToken,  // Token pendek
		"refresh_token": tokens.RefreshToken, // Token panjang (simpan di localstorage ?)
		"data":          admin,
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Refresh token is required"})
		return
	}

	newTokens, err := h.service.RefreshToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Token refreshed",
		"access_token":  newTokens.AccessToken,
		"refresh_token": newTokens.RefreshToken,
	})
}
