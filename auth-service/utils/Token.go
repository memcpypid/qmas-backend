package utils

import (
	"auth-service/config"
	"auth-service/helper"
	"auth-service/model"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"strconv"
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
			Issuer:    "auth-service",
			Subject:   userID,
			Audience:  []string{"qmas-client"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        sessionID,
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

func SetAccessTokenCookie(c *gin.Context, token string) {
	secure, err := strconv.ParseBool(os.Getenv("COOKIE_SECURE"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to Set Cookie JWT"})
		return
	}
	httpOnly, err := strconv.ParseBool(os.Getenv("COOKIE_HTTP_ONLY"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to Set Cookie JWT"})
		return
	}
	expirationTime := time.Now().Add(15 * time.Minute)
	http.SetCookie(c.Writer, &http.Cookie{
		Name:  os.Getenv("COOKIE_NAME_ACCESS"),
		Value: token,
		Path:  os.Getenv("COOKIE_PATH"),
		// Domain:   os.Getenv("DOMAIN"),  // Sesuaikan dengan domain Anda
		Expires:  expirationTime,       // Berlaku 1 jam
		HttpOnly: httpOnly,             // Mencegah akses JavaScript (XSS Protection)
		Secure:   secure,               // Hanya dikirim melalui HTTPS
		SameSite: http.SameSiteLaxMode, // SameSite=Lax untuk mencegah CSRF
	})
}

func SetRefreshTokenCookie(c *gin.Context, token string) {
	secure, err := strconv.ParseBool(os.Getenv("COOKIE_SECURE"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to Set Cookie JWT"})
		return
	}
	httpOnly, err := strconv.ParseBool(os.Getenv("COOKIE_HTTP_ONLY"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to Set Cookie JWT"})
		return
	}
	expirationTime := time.Now().Add(24 * time.Hour)
	http.SetCookie(c.Writer, &http.Cookie{
		Name:  os.Getenv("COOKIE_NAME_REFRESH"),
		Value: token,
		Path:  os.Getenv("COOKIE_PATH"),
		// Domain:   os.Getenv("DOMAIN"),  // Sesuaikan dengan domain Anda
		Expires:  expirationTime,       // Berlaku 1 jam
		HttpOnly: httpOnly,             // Mencegah akses JavaScript (XSS Protection)
		Secure:   secure,               // Hanya dikirim melalui HTTPS
		SameSite: http.SameSiteLaxMode, // SameSite=Lax untuk mencegah CSRF
	})
}

func ClearAuthCookies(c *gin.Context) {
	c.SetCookie(os.Getenv("COOKIE_NAME_ACCESS"), "", -1, "/", "", false, true)
	c.SetCookie(os.Getenv("COOKIE_NAME_REFRESH"), "", -1, "/", "", false, true)
}
func GenerateRandomString(length int) string {
	bytes := make([]byte, length/2)
	_, err := rand.Read(bytes)
	if err != nil {
		return ""
	}
	return hex.EncodeToString(bytes)
}

func GenerateCSRFToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return base64.URLEncoding.EncodeToString(b)
}
func CSRFTokenHandler(c *gin.Context) {
	csrfToken := GenerateCSRFToken()

	// Set token ke cookie agar bisa dibaca di frontend JS
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "X-CSRF-TOKEN",
		Value:    csrfToken,
		Path:     "/",
		HttpOnly: false, // agar bisa diakses lewat JS
		Secure:   false, // wajib true untuk HTTPS jika SameSite=None
		// SameSite: http.SameSiteNoneMode,
	})

	// Optional: kirim token juga lewat response body
	c.JSON(http.StatusOK, gin.H{
		"csrf_token": csrfToken,
	})
}
func RefreshToken(c *gin.Context) {
	refreshToken, err := c.Cookie(os.Getenv("COOKIE_NAME_REFRESH"))
	if err != nil || refreshToken == "" {
		helper.Error(c, http.StatusUnauthorized, "Token Tidak Ditemukan!", err.Error())
		return
	}

	var session model.Session
	err = config.DB.Where("refresh_token = ?", refreshToken).First(&session).Error
	if err != nil || session.ExpiresAt.Before(time.Now()) {
		helper.Error(c, http.StatusUnauthorized, "Refresh Token Tidak Valid!", err.Error())
		return
	}

	var user model.User
	if err := config.DB.First(&user, session.UserID).Error; err != nil {
		helper.Error(c, http.StatusUnauthorized, "User Tidak Valid!", err.Error())
		return
	}

	accessToken, err := GenerateAccessToken(user.ID.String(), user.Role, session.ID.String())
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Access Token!", err.Error())
	}
	SetAccessTokenCookie(c, accessToken)

	helper.Success(c, http.StatusOK, "Acces Token Berhasil Diperbarui!", gin.H{})
}
