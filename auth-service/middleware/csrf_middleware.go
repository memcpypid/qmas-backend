package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func CSRFMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		// Skip CSRF check for safe methods
		if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
			c.Next()
			return
		}

		// Ambil token dari header dan cookie
		headerToken := c.GetHeader("X-CSRF-TOKEN")
		cookieToken, err := c.Cookie("X-CSRF-TOKEN")

		if err != nil || headerToken == "" || cookieToken == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Missing CSRF token"})
			return
		}

		// Bandingkan header dan cookie
		if strings.TrimSpace(headerToken) != strings.TrimSpace(cookieToken) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Invalid CSRF token"})
			return
		}

		c.Next()
	}
}
