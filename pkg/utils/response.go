package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Ini fungsi yang Anda panggil tadi
func ResponseError(c *gin.Context, code int, message string, errMessage string) {
	c.JSON(code, Response{
		Success: false,
		Message: message,
		Error:   errMessage,
	})
}

func ResponseSuccess(c *gin.Context, data interface{}, message string) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": message,
		"data":    data,
	})
}
