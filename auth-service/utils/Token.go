package utils

import (
	"auth-service/config"
	"auth-service/helper"
	"auth-service/model"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenClaims struct {
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
	Session string `json:"session"`
	IsAdmin bool   `json:"is_admin"`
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

func GenerateAccessToken(userID, role, sessionID string, IsAdmin bool) (string, error) {
	return generateToken(userID, role, sessionID, IsAdmin, 15*time.Minute)
}

func generateToken(userID, role, sessionID string, IsAdmin bool, duration time.Duration) (string, error) {
	claims := TokenClaims{
		UserID:  userID,
		Role:    role,
		Session: sessionID,
		IsAdmin: IsAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "auth-service",
			Subject:   userID,
			Audience:  []string{"qmas-service"},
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
		Name:     os.Getenv("COOKIE_NAME_ACCESS"),
		Value:    token,
		Path:     os.Getenv("COOKIE_PATH"),
		Domain:   os.Getenv("DOMAIN"),  // Sesuaikan dengan domain Anda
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
		Name:     os.Getenv("COOKIE_NAME_REFRESH"),
		Value:    token,
		Path:     os.Getenv("COOKIE_PATH"),
		Domain:   os.Getenv("DOMAIN"),  // Sesuaikan dengan domain Anda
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
		helper.Error(c, http.StatusUnauthorized, "Token tidak ditemukan!", "Refresh token tidak tersedia di cookie")
		return
	}

	hashedToken := HashToken(refreshToken)

	var oldSession model.Session
	tx := config.DB.Where("refresh_token = ?", hashedToken).First(&oldSession)

	if tx.Error != nil {
		helper.Error(c, http.StatusUnauthorized, "Token tidak valid atau sudah digunakan!", "Kemungkinan token telah direuse")
		return
	}

	if oldSession.ExpiresAt.Before(time.Now()) {
		helper.Error(c, http.StatusUnauthorized, "Refresh token sudah kadaluarsa!", "Silakan login ulang")
		return
	}

	if oldSession.UserAgent != "" && oldSession.UserAgent != c.Request.UserAgent() {
		helper.Error(c, http.StatusUnauthorized, "Perangkat tidak dikenali!", "User-Agent tidak cocok")
		return
	}
	if oldSession.IP != "" && oldSession.IP != c.ClientIP() {
		helper.Error(c, http.StatusUnauthorized, "Alamat IP tidak cocok!", "IP tidak valid")
		return
	}
	var user model.User
	if err := config.DB.First(&user, oldSession.UserID).Error; err != nil {
		helper.Error(c, http.StatusUnauthorized, "User tidak ditemukan!", err.Error())
		return
	}
	if err := config.DB.Delete(&oldSession).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menghapus session lama!", err.Error())
		return
	}
	newRawRefreshToken := GenerateRandomString(64)
	newHashedRefreshToken := HashToken(newRawRefreshToken)

	newSession := model.Session{
		ID:           uuid.New(),
		UserID:       user.ID,
		RefreshToken: newHashedRefreshToken,
		UserAgent:    c.Request.UserAgent(),
		IP:           c.ClientIP(),
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(24 * time.Hour),
	}

	if err := config.DB.Create(&newSession).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal membuat sesi baru!", err.Error())
		return
	}
	accessToken, err := GenerateAccessToken(user.ID.String(), user.Role, newSession.ID.String(), user.IsAdmin)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal membuat access token!", err.Error())
		return
	}
	SetAccessTokenCookie(c, accessToken)
	SetRefreshTokenCookie(c, newRawRefreshToken)
	helper.Success(c, http.StatusOK, "Access token berhasil diperbarui!", gin.H{})
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
