package middleware

import (
	"net/http"

	"auth-service/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(role ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ambil token dari cookie
		token, err := c.Cookie("access_token")
		if err != nil || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "No token in cookie"})
			return
		}

		// Parse token JWT
		claims, err := utils.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		// Cek role yang diperbolehkan
		allowed := false
		for _, r := range role {
			if claims.Role == r {
				allowed = true
				break
			}
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
			return
		}

		// Set context untuk dipakai controller
		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}
