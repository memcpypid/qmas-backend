package middleware

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// GatewayIdentity hanya menerjemahkan header tepercaya dari API Gateway ke Gin context.
// Middleware ini tidak melakukan autentikasi atau authorization.
func GatewayIdentity() gin.HandlerFunc {
	return func(c *gin.Context) {
		if value := c.GetHeader("X-User-ID"); value != "" {
			c.Set("userID", value)
		}
		if value := c.GetHeader("X-User-Role"); value != "" {
			c.Set("role", value)
		}
		if value := c.GetHeader("X-Session-ID"); value != "" {
			c.Set("sessionID", value)
		}
		if value, err := strconv.ParseBool(c.GetHeader("X-User-IsAdmin")); err == nil {
			c.Set("IsAdmin", value)
		}
		c.Next()
	}
}
