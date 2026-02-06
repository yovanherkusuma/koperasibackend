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
