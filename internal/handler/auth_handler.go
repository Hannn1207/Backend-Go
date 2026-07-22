package handler

import (
	"net/http"

	"backend/internal/auth"
	"github.com/gin-gonic/gin"
)

func GenerateToken(c *gin.Context) {
	var payload struct {
		Username string `json:"username" binding:"required"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username wajib diisi"})
		return
	}

	token, err := auth.GenerateToken(payload.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}
