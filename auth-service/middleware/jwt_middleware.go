package middleware

import (
	"net/http"
	"os"

	"auth-service/config"
	"auth-service/helper"
	"auth-service/model"
	"auth-service/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(roles []string, IsaAdmin []bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(os.Getenv("COOKIE_NAME_ACCESS"))
		if err != nil || token == "" {
			helper.Error(c, http.StatusForbidden, "Access token tidak ditemukan", err.Error())
			return
		}

		claims, err := utils.ParseToken(token)
		if err != nil {
			helper.Error(c, http.StatusForbidden, "Access token tidak valid", err.Error())
			return
		}

		// Validasi session di DB
		var session model.Session
		if err := config.DB.First(&session, "id = ? AND user_id = ?", claims.Session, claims.UserID).Error; err != nil {
			helper.Error(c, http.StatusUnauthorized, "Session tidak ditemukan atau tidak valid", err.Error())
			return
		}

		// Validasi role
		allowed := false
		for _, r := range roles {
			if claims.Role == r {
				allowed = true
				break
			}
		}
		if !allowed {
			helper.Error(c, http.StatusUnauthorized, "Akses ditolak", "Role tidak diizinkan")
			return
		}
		Admin := false
		for _, A := range IsaAdmin {
			if claims.IsAdmin == A {
				Admin = true
				break
			}
		}
		if !Admin {
			helper.Error(c, http.StatusUnauthorized, "Akses ditolak", "Role tidak diizinkan")
			return
		}
		// Set ke context
		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Set("sessionID", claims.Session)
		c.Set("IsAdmin", claims.IsAdmin)
		c.Next()
	}
}
