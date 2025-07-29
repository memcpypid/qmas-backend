package controller

import (
	"auth-service/config"
	"auth-service/helper"
	"auth-service/model"
	"auth-service/utils"
	"fmt"
	"net/http"

	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var input struct {
	Email        string    `json:"email"`
	Password     string    `json:"password"`
	Role         string    `json:"role"`
	Verified     bool      `json:"verified"`
	NamaDepan    string    `json:"nama_depan"`
	NamaBelakang string    `json:"nama_belakang"`
	NoWA         string    `json:"no_wa"`
	Alamat       string    `json:"alamat"`
	DaerahID     uuid.UUID `json:"daerah_id"`  // Foreign Key ke Daerah
	WilayahID    uuid.UUID `json:"wilayah_id"` // Foreign Key ke Wilayah
}

func RegisterAdmin(c *gin.Context) {
	IsAdmin, exists := c.Get("IsAdmin")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}
	isAdminBool, ok := IsAdmin.(bool)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Gagal konversi bool")
		return
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Form Data Kurang Lengkap!", err.Error())
		return
	}
	if input.Role == "admin_pusat" && !isAdminBool {
		helper.Error(c, http.StatusUnauthorized, "Tidak Memiliki Ijin untuk Menambahkan Akun Ini!", "Tidak Memiliki Ijin untuk Menambahkan Akun Ini!")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Enkripsi Password!", err.Error())
		return
	}

	user := model.User{
		Email:    input.Email,
		Password: string(hashedPassword),
		Role:     input.Role,
		Verified: input.Verified,
		IsAdmin:  false,
	}

	tx := config.DB.Begin()
	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key value") && strings.Contains(err.Error(), "uni_users_email") {
			helper.Error(c, http.StatusBadRequest, "Email sudah terdaftar, silakan gunakan email lain.", err.Error())
			return
		}
		helper.Error(c, http.StatusBadRequest, "Gagal Menambahkan User!", err.Error())
		return
	}
	fmt.Println(user.ID)
	dataUser := model.DataUser{
		UserID:       user.ID,
		NamaDepan:    input.NamaDepan,
		NamaBelakang: input.NamaBelakang,
		NoWA:         input.NoWA,
		Alamat:       input.Alamat,
		DaerahID:     input.DaerahID,
		WilayahID:    input.WilayahID,
	}

	if err := tx.Create(&dataUser).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusBadRequest, "Gagal Menambahkan Data User!", err.Error())
		return
	}

	tx.Commit()

	encrypted, err := utils.EncryptAESJSON(user)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Encrypt Data!", err.Error())
		return
	}

	helper.Success(c, http.StatusCreated, "Berhasil Menambahkan Data User!", encrypted)
}

func RegisterDistributor(c *gin.Context) {

	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Form Data Kurang Lengkap!", err.Error())
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Enkripsi Password!", err.Error())
		return
	}

	user := model.User{
		Email:    input.Email,
		Password: string(hashedPassword),
		Role:     input.Role,
	}

	tx := config.DB.Begin()
	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key value") && strings.Contains(err.Error(), "uni_users_email") {
			helper.Error(c, http.StatusBadRequest, "Email sudah terdaftar, silakan gunakan email lain.", err.Error())
			return
		}
		helper.Error(c, http.StatusBadRequest, "Gagal Menambahkan User!", err.Error())
		return
	}
	fmt.Println(user.ID)
	dataUser := model.DataUser{
		UserID:       user.ID,
		NamaDepan:    input.NamaDepan,
		NamaBelakang: input.NamaBelakang,
		NoWA:         input.NoWA,
		Alamat:       input.Alamat,
		DaerahID:     input.DaerahID,
		WilayahID:    input.WilayahID,
	}

	if err := tx.Create(&dataUser).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusBadRequest, "Gagal Menambahkan Data User!", err.Error())
		return
	}

	tx.Commit()

	encrypted, err := utils.EncryptAESJSON(user)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Encrypt Data!", err.Error())
		return
	}

	helper.Success(c, http.StatusCreated, "Berhasil Menambahkan Data User!", encrypted)
}

func Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Form tidak valid!", err.Error())
		return
	}

	var user model.User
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
	accessToken, err := utils.GenerateAccessToken(user.ID.String(), user.Role, session.ID.String(), user.IsAdmin)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal membuat akses token!", err.Error())
		return
	}
	utils.SetAccessTokenCookie(c, accessToken)
	utils.SetRefreshTokenCookie(c, rawRefreshToken)
	helper.Success(c, http.StatusOK, "Login berhasil!", gin.H{})
}

func Logout(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}

	var user model.User
	if err := config.DB.First(&user, "id = ?", userID).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "User tidak ditemukan!", err.Error())
		return
	}

	// Hapus semua session milik user ini
	if err := config.DB.Where("user_id = ?", userID).Delete(&model.Session{}).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menghapus sesi!", err.Error())
		return
	}

	// Update waktu logout
	if err := config.DB.Model(&user).Update("last_logout", time.Now()).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan waktu logout!", err.Error())
		return
	}

	// Hapus cookie token
	utils.ClearAuthCookies(c)

	helper.Success(c, http.StatusOK, "Logout berhasil!", gin.H{})
}
func GetAllUserAdmin(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}
	var user []model.User
	if result := config.DB.Preload("DataUser").Where("id != ? AND is_admin !=?", userID, true).Find(&user); result.Error != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Mengambil Data User!", result.Error.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(user)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data!", encrypted)
}

func GetUserAuth(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}

	var user model.User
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

func UpdateAdminGudang(c *gin.Context) {
	userID := c.Param("user_id")
	IsAdmin, exists := c.Get("IsAdmin")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}
	isAdminBool, ok := IsAdmin.(bool)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Gagal konversi bool")
		return
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Form Data Kurang Lengkap!", err.Error())
		return
	}
	if !isAdminBool {
		helper.Error(c, http.StatusUnauthorized, "Tidak Memiliki Ijin untuk Mengubah Akun Ini!", "Tidak Memiliki Ijin untuk Mengubah Akun Ini!")
		return
	}

	var user model.User
	if err := config.DB.First(&user, "id = ?", userID).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "User Tidak Ditemukan!", err.Error())
		return
	}

	tx := config.DB.Begin()
	if input.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal Enkripsi Password!", err.Error())
			return
		}
		user.Password = string(hashedPassword)
	}

	user.Email = input.Email
	user.Role = input.Role
	user.Verified = input.Verified
	user.IsAdmin = false

	if err := tx.Save(&user).Error; err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key value") && strings.Contains(err.Error(), "uni_users_email") {
			helper.Error(c, http.StatusBadRequest, "Email sudah terdaftar, silakan gunakan email lain.", err.Error())
			return
		}
		helper.Error(c, http.StatusBadRequest, "Gagal Memperbarui User!", err.Error())
		return
	}

	var dataUser model.DataUser
	if err := tx.First(&dataUser, "user_id = ?", user.ID).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Data User Tidak Ditemukan!", err.Error())
		return
	}

	dataUser.NamaDepan = input.NamaDepan
	dataUser.NamaBelakang = input.NamaBelakang
	dataUser.NoWA = input.NoWA
	dataUser.Alamat = input.Alamat
	dataUser.DaerahID = input.DaerahID
	dataUser.WilayahID = input.WilayahID

	if err := tx.Save(&dataUser).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusBadRequest, "Gagal Memperbarui Data User!", err.Error())
		return
	}

	tx.Commit()

	encrypted, err := utils.EncryptAESJSON(user)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Encrypt Data!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil Memperbarui Data User!", encrypted)
}
func UpdateUserAuth(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Form Data Kurang Lengkap!", err.Error())
		return
	}

	var user model.User
	if err := config.DB.First(&user, "id = ?", userID).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "User Tidak Ditemukan!", err.Error())
		return
	}

	tx := config.DB.Begin()

	// Update password hanya jika dikirim
	if input.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal Enkripsi Password!", err.Error())
			return
		}
		user.Password = string(hashedPassword)
	}

	user.Email = input.Email
	user.Role = input.Role
	user.Verified = input.Verified

	if err := tx.Save(&user).Error; err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "duplicate key value") && strings.Contains(err.Error(), "uni_users_email") {
			helper.Error(c, http.StatusBadRequest, "Email sudah terdaftar, silakan gunakan email lain.", err.Error())
			return
		}
		helper.Error(c, http.StatusBadRequest, "Gagal Memperbarui User!", err.Error())
		return
	}

	var dataUser model.DataUser
	if err := tx.First(&dataUser, "user_id = ?", user.ID).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Data User Tidak Ditemukan!", err.Error())
		return
	}

	dataUser.NamaDepan = input.NamaDepan
	dataUser.NamaBelakang = input.NamaBelakang
	dataUser.NoWA = input.NoWA
	dataUser.Alamat = input.Alamat
	dataUser.DaerahID = input.DaerahID
	dataUser.WilayahID = input.WilayahID

	if err := tx.Save(&dataUser).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusBadRequest, "Gagal Memperbarui Data User!", err.Error())
		return
	}

	tx.Commit()

	encrypted, err := utils.EncryptAESJSON(user)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Encrypt Data!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil Memperbarui Data User!", encrypted)
}
func DeleteUser(c *gin.Context) {
	userID := c.Param("user_id")
	IsAdmin, exists := c.Get("IsAdmin")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}
	isAdminBool, ok := IsAdmin.(bool)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Gagal konversi bool")
		return
	}
	if !isAdminBool {
		helper.Error(c, http.StatusUnauthorized, "Tidak Memiliki Ijin untuk Menghapus Akun Ini!", "Tidak Memiliki Ijin untuk Menghapus Akun Ini!")
		return
	}
	if err := config.DB.Delete(&model.User{}, "id = ?", userID).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Menghapus Akun User!", err.Error())
		return
	}
	if err := config.DB.Delete(&model.DataUser{}, "user_id = ?", userID).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Menghapus Data User!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Menghapus Akun Dan Data User!", nil)
}
