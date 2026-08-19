package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type tokenClaims struct {
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
	IsAdmin bool   `json:"is_admin"`
	Session string `json:"session"`
	jwt.RegisteredClaims
}

// JWTAuth validates the JWT cookie and injects X-User-* headers into the forwarded request.
// If no cookie is present the request passes through — downstream services enforce their own auth.
// If a cookie IS present but invalid, the gateway rejects with 401.
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		cookieName := os.Getenv("COOKIE_NAME_ACCESS")
		secret := []byte(os.Getenv("JWT_SECRET"))

		tokenStr, err := c.Cookie(cookieName)
		if err != nil || strings.TrimSpace(tokenStr) == "" {
			c.Next()
			return
		}
		tokenStr = strings.TrimPrefix(tokenStr, "Bearer ")

		parsed, err := jwt.ParseWithClaims(tokenStr, &tokenClaims{}, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return secret, nil
		})
		if err != nil || !parsed.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "Token tidak valid atau sudah kadaluarsa",
			})
			return
		}

		claims, ok := parsed.Claims.(*tokenClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Token tidak valid"})
			return
		}

		isAdmin := "false"
		if claims.IsAdmin {
			isAdmin = "true"
		}
		c.Request.Header.Set("X-User-ID", claims.UserID)
		c.Request.Header.Set("X-User-Role", claims.Role)
		c.Request.Header.Set("X-User-IsAdmin", isAdmin)
		c.Next()
	}
}
