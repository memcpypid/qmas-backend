package controller

import (
	"auth-service/config"
	"auth-service/model"
	"auth-service/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var input struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func Register(c *gin.Context) {
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status_code": http.StatusBadRequest, "error": err.Error()})
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	user := model.User{
		Email:    input.Email,
		Password: string(hashedPassword),
		Role:     input.Role,
	}
	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status_code": http.StatusBadRequest, "error": err.Error()})
		return
	}

	encrypted, err := utils.EncryptAESJSON(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status_code": http.StatusInternalServerError, "error": "Gagal Melakukan Ddecrypt Data!"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": encrypted})
}

func Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status_code": http.StatusBadRequest, "error": err.Error()})
		return
	}

	var user model.User
	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"status_code": http.StatusUnauthorized, "error": "Email Atau Password yang Anda Masukkan Salah!"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"status_code": http.StatusUnauthorized, "error": "Email Atau Password yang Anda Masukkan Salah!"})
		return
	}

	// Hapus session lama
	config.DB.Where("user_id = ?", user.ID).Delete(&model.Session{})

	refreshToken := utils.GenerateRandomString(64)

	// Simpan refresh token ke DB
	session := model.Session{
		ID:           uuid.New(),
		UserID:       user.ID,
		RefreshToken: refreshToken,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(7 * 24 * time.Hour),
	}
	config.DB.Create(&session)
	accessToken, _ := utils.GenerateAccessToken(user.ID.String(), user.Role, session.ID.String())
	utils.SetAccessTokenCookie(c, accessToken)
	utils.SetRefreshTokenCookie(c, refreshToken)

	c.JSON(http.StatusOK, gin.H{"message": "Login Berhasil!"})
}

func Logout(c *gin.Context) {
	userID, exists := c.Get("userID")
	if exists {
		// Hapus session dari DB
		config.DB.Where("user_id = ?", userID).Delete(&model.Session{})
	}

	// Hapus cookies
	utils.ClearAuthCookies(c)

	c.JSON(http.StatusOK, gin.H{"message": "Logout Berhasil!"})
}

func GetUser(c *gin.Context) {
	userID := c.MustGet("userID")
	var user model.User
	config.DB.Preload("DataUser").Preload("DataUser.Wilayah").Preload("DataUser.Daerah").First(&user, "id = ?", userID)

	encrypted, err := utils.EncryptAESJSON(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status_code": http.StatusInternalServerError, "error": "Gagal Melakukan Ddecrypt Data!"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": encrypted})
}

func RefreshToken(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil || refreshToken == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Refresh token missing"})
		return
	}

	var session model.Session
	err = config.DB.Where("refresh_token = ?", refreshToken).First(&session).Error
	if err != nil || session.ExpiresAt.Before(time.Now()) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired refresh token"})
		return
	}

	var user model.User
	if err := config.DB.First(&user, session.UserID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	accessToken, _ := utils.GenerateAccessToken(user.ID.String(), user.Role, session.ID.String())
	utils.SetAccessTokenCookie(c, accessToken)

	c.JSON(http.StatusOK, gin.H{"message": "Token refreshed successfully"})
}
