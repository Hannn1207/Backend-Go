package middleware

import (
	"net/http"
	"strings"

	"backend/internal/auth"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorization := c.GetHeader("Authorization")
		if authorization == "" || !strings.HasPrefix(authorization, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token diperlukan"})
			return
		}

		tokenString := strings.TrimPrefix(authorization, "Bearer ")
		tokenString = strings.TrimSpace(tokenString)

		claims, err := auth.ValidateToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token tidak valid"})
			return
		}

		c.Set("username", claims.Username)
		c.Next()
	}
}
