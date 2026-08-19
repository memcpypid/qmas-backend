package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Unauthorized"})
		return
	}
	c.Set("userID", userID)
	c.Set("role", c.GetHeader("X-User-Role"))
	c.Set("IsAdmin", c.GetHeader("X-User-IsAdmin") == "true")
	c.Next()
}
