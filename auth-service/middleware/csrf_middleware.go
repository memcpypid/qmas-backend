package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CSRFMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// CSRF token harus dikirim di header atau body
		csrfToken := c.GetHeader("X-CSRF-TOKEN")
		sessionToken, _ := c.Cookie("csrf_token")

		if c.Request.Method != "GET" && csrfToken != sessionToken {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Invalid CSRF token"})
			return
		}

		c.Next()
	}
}
