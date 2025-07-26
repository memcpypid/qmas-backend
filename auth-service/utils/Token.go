package utils

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type TokenClaims struct {
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
	Session string `json:"session"`
	jwt.RegisteredClaims
}

var jwtSecret []byte

func InitJWT() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		panic("JWT_SECRET is not set")
	}
	jwtSecret = []byte(secret)
}

func GenerateAccessToken(userID, role, sessionID string) (string, error) {
	return generateToken(userID, role, sessionID, 15*time.Minute)
}

func generateToken(userID, role, sessionID string, duration time.Duration) (string, error) {
	claims := TokenClaims{
		UserID:  userID,
		Role:    role,
		Session: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}
func IsTokenExpired(claims *TokenClaims) bool {
	if claims.ExpiresAt == nil {
		return true
	}
	return claims.ExpiresAt.Before(time.Now())
}
func ParseToken(tokenStr string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Pastikan algoritma benar
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}
	return claims, nil
}

// SetAccessTokenCookie mengatur cookie access token
func SetAccessTokenCookie(c *gin.Context, token string) {
	c.SetCookie(
		"access_token", // nama cookie
		token,          // isi token
		15*60,          // expired dalam detik (15 menit)
		"/",            // path
		"",             // domain (kosong berarti default)
		false,          // secure (set true jika HTTPS)
		true,           // httpOnly
	)
}

// GenerateRandomString menghasilkan string acak hex sepanjang `length` karakter
func GenerateRandomString(length int) string {
	bytes := make([]byte, length/2)
	_, err := rand.Read(bytes)
	if err != nil {
		return ""
	}
	return hex.EncodeToString(bytes)
}

// SetRefreshTokenCookie mengatur cookie refresh token
func SetRefreshTokenCookie(c *gin.Context, token string) {
	c.SetCookie(
		"refresh_token",                     // nama cookie
		token,                               // isi token
		int((7 * 24 * time.Hour).Seconds()), // expired 7 hari
		"/",
		"",
		false,
		true,
	)
}

// ClearAuthCookies menghapus semua auth cookies
func ClearAuthCookies(c *gin.Context) {
	c.SetCookie("access_token", "", -1, "/", "", false, true)
	c.SetCookie("refresh_token", "", -1, "/", "", false, true)
}
