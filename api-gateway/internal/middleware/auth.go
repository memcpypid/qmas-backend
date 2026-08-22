package middleware

import (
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
// If no cookie is present, or the cookie is present but invalid/expired, the request still
// passes through with no X-User-* headers set — downstream services enforce their own auth
// for routes that need it. The gateway must never reject here: public routes (login,
// refresh-token, and other unauthenticated endpoints) would otherwise become permanently
// unreachable for any client still carrying a stale/expired access-token cookie.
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
			c.Next()
			return
		}

		claims, ok := parsed.Claims.(*tokenClaims)
		if !ok {
			c.Next()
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
