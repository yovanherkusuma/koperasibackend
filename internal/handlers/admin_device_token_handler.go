package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AdminDeviceTokenService interface {
	Save(ctx context.Context, adminID int64, token string) error
}

type AdminDeviceTokenHandler struct {
	service AdminDeviceTokenService
}

func NewAdminDeviceTokenHandler(
	service AdminDeviceTokenService,
) *AdminDeviceTokenHandler {
	return &AdminDeviceTokenHandler{service: service}
}

type saveDeviceTokenRequest struct {
	FCMToken string `json:"fcm_token" binding:"required"`
}

func (h *AdminDeviceTokenHandler) Save(c *gin.Context) {
	adminIDAny, exists := c.Get("admin_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	adminID := adminIDAny.(int64)

	var req saveDeviceTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Save(c.Request.Context(), adminID, req.FCMToken); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed save token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
