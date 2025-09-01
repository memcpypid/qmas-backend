package controller

import (
	"auth-service/config"
	"auth-service/helper"
	"auth-service/model"
	"auth-service/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type RegisterRequest struct {
	Email       string              `json:"email" binding:"required,email"`
	Password    string              `json:"password" binding:"required,min=6"`
	Role        string              `json:"role" binding:"required"`
	DataUser    DataUserRequest     `json:"data_user" binding:"required"`
	Agent       *AgentRequest       `json:"agent,omitempty"`
	Distributor *DistributorRequest `json:"distributor,omitempty"`
}

type DataUserRequest struct {
	NamaDepan    string    `json:"nama_depan"`
	NamaBelakang string    `json:"nama_belakang"`
	NoWA         string    `json:"no_wa"`
	Alamat       string    `json:"alamat"`
	DaerahID     uuid.UUID `json:"daerah_id"`
	WilayahID    uuid.UUID `json:"wilayah_id"`
}

type AgentRequest struct {
	NamaAgen   string `json:"nama_agen"`
	AlamatAgen string `json:"alamat_agen"`
}

type DistributorRequest struct {
	NamaDistributor   string `json:"nama_distributor"`
	AlamatDistributor string `json:"alamat_distributor"`
}

func RegisterEcommerce(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, http.StatusBadRequest, "Format Data Yang DiMasukkan Salah!", err.Error())
		return
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi password", err.Error())
		return
	}
	someRandomString := utils.GenerateRandomString(100)
	tokenExpiredAt := time.Now().Add(30 * time.Minute)
	user := model.UserEcommerce{
		Email:             req.Email,
		Password:          string(hashedPassword),
		Role:              req.Role,
		Verified:          false,
		VerificationToken: someRandomString,
		TokenExpiredAt:    &tokenExpiredAt,
	}

	tx := config.DB.Begin()

	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusBadRequest, "Email sudah digunakan", err.Error())
		return
	}

	dataUser := model.DataUserEcommerce{
		UserID:       user.ID,
		NamaDepan:    req.DataUser.NamaDepan,
		NamaBelakang: req.DataUser.NamaBelakang,
		NoWA:         req.DataUser.NoWA,
		Alamat:       req.DataUser.Alamat,
		DaerahID:     req.DataUser.DaerahID,
		WilayahID:    req.DataUser.WilayahID,
	}
	if err := tx.Create(&dataUser).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan data user", err.Error())
		return
	}

	if req.Role == "agent" && req.Agent != nil {
		agent := model.Agen{
			UserDataID: dataUser.ID,
			NamaAgen:   req.Agent.NamaAgen,
			AlamatAgen: req.Agent.AlamatAgen,
		}
		if err := tx.Create(&agent).Error; err != nil {
			tx.Rollback()

			helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan data agent", err.Error())
			return
		}
	}

	// Simpan data distributor
	if req.Role == "distributor" && req.Distributor != nil {
		dist := model.Distributor{
			UserDataID:        dataUser.ID,
			NamaDepan:         req.Distributor.NamaDistributor,
			AlamatDistributor: req.Distributor.AlamatDistributor,
		}
		if err := tx.Create(&dist).Error; err != nil {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan data distributor", err.Error())
			return
		}
	}
	tx.Commit()
	helper.Success(c, http.StatusCreated, "Register Berhasil!,Silahkan Cek Email Anda Untuk Verifikasi Akun!", gin.H{"token": someRandomString, "nama": dataUser.NamaDepan + " " + dataUser.NamaBelakang, "email": user.Email})
}
func LoginEcommerce(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Form tidak valid!", err.Error())
		return
	}

	var user model.UserEcommerce
	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		helper.Error(c, http.StatusUnauthorized, "Email atau password salah!", "User tidak ditemukan")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		helper.Error(c, http.StatusUnauthorized, "Email atau password salah!", "Password salah")
		return
	}

	if !user.Verified {
		helper.Error(c, http.StatusForbidden, "Akun belum diverifikasi!", "Silakan verifikasi akun Anda.")
		return
	}
	config.DB.Where("user_id = ?", user.ID).Delete(&model.Session{})
	rawRefreshToken := utils.GenerateRandomString(64)
	hashedRefreshToken := utils.HashToken(rawRefreshToken)
	session := model.Session{
		ID:           uuid.New(),
		UserID:       user.ID,
		RefreshToken: hashedRefreshToken,
		CreatedAt:    time.Now(),
		ExpiresAt:    time.Now().Add(24 * time.Hour),
		UserAgent:    c.Request.UserAgent(),
		IP:           c.ClientIP(),
	}

	if err := config.DB.Create(&session).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal membuat sesi login!", err.Error())
		return
	}
	if err := config.DB.Model(&user).Update("last_login", time.Now()).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan waktu login!", err.Error())
		return
	}
	accessToken, err := utils.GenerateAccessToken(user.ID.String(), user.Role, session.ID.String(), false)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal membuat akses token!", err.Error())
		return
	}
	utils.SetAccessTokenCookie(c, accessToken)
	utils.SetRefreshTokenCookie(c, rawRefreshToken)
	encrypted, err := utils.EncryptAESJSON(user.Role)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Encrypt Data!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Login Berhasi!", encrypted)
}
func LogoutEcommerce(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}
	var user model.UserEcommerce
	if err := config.DB.First(&user, "id = ?", userID).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "User tidak ditemukan!", err.Error())
		return
	}
	if err := config.DB.Where("user_id = ?", userID).Delete(&model.Session{}).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menghapus sesi!", err.Error())
		return
	}
	if err := config.DB.Model(&user).Update("last_logout", time.Now()).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan waktu logout!", err.Error())
		return
	}
	utils.ClearAuthCookies(c)
	helper.Success(c, http.StatusOK, "Logout berhasil!", gin.H{})
}
func VerifikasiAkunEcommerce(c *gin.Context) {
	var input struct {
		Token string `json:"token" binding:"required"` // token plain
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Token tidak ditemukan!", err.Error())
		return
	}

	db := config.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			db.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Terjadi panic", "")
		}
	}()

	var user model.UserEcommerce
	if err := db.Where("verified = ? AND verification_token = ?", false, input.Token).First(&user).Error; err != nil {
		db.Rollback()
		if err == gorm.ErrRecordNotFound {
			helper.Error(c, http.StatusNotFound, "Token verifikasi tidak valid atau user sudah diverifikasi", "")
			return
		}
		helper.Error(c, http.StatusInternalServerError, "Terjadi kesalahan server", err.Error())
		return
	}

	if user.TokenExpiredAt != nil && time.Now().After(*user.TokenExpiredAt) {
		db.Rollback()
		helper.Error(c, http.StatusRequestTimeout, "Token verifikasi telah kedaluwarsa", "")
		return
	}
	user.Verified = true
	user.VerificationToken = ""
	user.TokenExpiredAt = nil
	if err := db.Save(&user).Error; err != nil {
		db.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal memperbarui status user", err.Error())
		return
	}
	if err := db.Commit().Error; err != nil {
		db.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal commit transaction", err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Akun berhasil diverifikasi, silakan login.",
	})
}
func GetUserAuthEcommerce(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}

	var user model.UserEcommerce
	if err := config.DB.Preload("DataUser").
		Preload("DataUser.Wilayah").
		Preload("DataUser.Daerah").
		First(&user, "id = ?", userID).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "User tidak ditemukan!", err.Error())
		return
	}

	encrypted, err := utils.EncryptAESJSON(user)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal enkripsi data!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil mengambil data!", encrypted)
}
