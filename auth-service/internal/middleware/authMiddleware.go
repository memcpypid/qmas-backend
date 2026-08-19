package middleware

import (
	"auth-service/internal/config"
	"auth-service/internal/entity"
	"auth-service/internal/utils"
	"auth-service/pkg/response"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(os.Getenv("COOKIE_NAME_ACCESS"))
		if err != nil || token == "" {
			response.Error(c, http.StatusForbidden, "Access token tidak ditemukan", "")
			return
		}
		claims, err := utils.ParseToken(token)
		if err != nil {
			response.Error(c, http.StatusForbidden, "Access token tidak valid", err.Error())
			return
		}
		var session entity.Session
		if err := config.DB.First(&session, "id = ? AND user_id = ?", claims.Session, claims.UserID).Error; err != nil {
			response.Error(c, http.StatusUnauthorized, "Session tidak valid", err.Error())
			return
		}
		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Set("sessionID", claims.Session)
		c.Set("IsAdmin", claims.IsAdmin)
		c.Next()
	}
}
