package controller

import (
	"gudang-service/config"
	"gudang-service/helper"
	"gudang-service/model"
	"gudang-service/utils"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CreateGudangRequest struct {
	Nama      string   `json:"nama" binding:"required"`
	Alamat    string   `json:"alamat" binding:"required"`
	DaerahID  string   `json:"daerah_id" binding:"required,uuid"`
	WilayahID string   `json:"wilayah_id" binding:"required,uuid"`
	UserIDs   []string `json:"user_ids" binding:"required"` // <- Ini array of UUID string
}

func CreateGudang(c *gin.Context) {
	var input CreateGudangRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Input tidak valid!", err.Error())
		return
	}
	tx := config.DB.Begin()
	gudang := model.Gudang{
		Nama:      input.Nama,
		Alamat:    input.Alamat,
		DaerahID:  uuid.MustParse(input.DaerahID),
		WilayahID: uuid.MustParse(input.WilayahID),
	}
	if err := tx.Create(&gudang).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan Data Gudang!", err.Error())
		return
	}
	for _, userID := range input.UserIDs {
		if err := tx.Create(&model.GudangUser{
			GudangID: gudang.ID,
			UserID:   uuid.MustParse(userID),
		}).Error; err != nil {
			if strings.Contains(err.Error(), "duplicate key value") && strings.Contains(err.Error(), "uni_user_per_gudang") {
				helper.Error(c, http.StatusBadRequest, "Akun sudah Terdaftar Pada Gudang Yang Lain, Silakan Pilih Akun Lain", err.Error())
				return
			}
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan User Gudang!", err.Error())
			return
		}

	}
	encrypted, err := utils.EncryptAESJSON(gudang)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	tx.Commit()
	helper.Success(c, http.StatusCreated, "Gudang berhasil dibuat!", encrypted)
}

func GetAllGudang(c *gin.Context) {
	var gudangs []model.Gudang
	var total int64

	limitQuery := c.DefaultQuery("limit", "10")
	offsetQuery := c.DefaultQuery("offset", "0")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	limit, err := strconv.Atoi(limitQuery)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 10
	}
	offset, err := strconv.Atoi(offsetQuery)
	if err != nil || offset < 0 {
		offset = 0
	}

	db := config.DB.Preload("UserIDs").Model(&model.Gudang{})
	layout := "2006-01-02"
	if startDate != "" && endDate != "" {
		if _, err := time.Parse(layout, startDate); err != nil {
			helper.Error(c, http.StatusBadRequest, "Format start_date salah (YYYY-MM-DD)", err.Error())
			return
		}
		if _, err := time.Parse(layout, endDate); err != nil {
			helper.Error(c, http.StatusBadRequest, "Format end_date salah (YYYY-MM-DD)", err.Error())
			return
		}
		db = db.Where("created_at BETWEEN ? AND ?", startDate+" 00:00:00", endDate+" 23:59:59")
	}

	if err := db.Count(&total).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menghitung data", err.Error())
		return
	}
	if err := db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&gudangs).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(gudangs)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.SuccessPagination(c, http.StatusOK, "Berhasil ambil data Gudang!", encrypted, limit, offset, int(total))
}

func GetGudangByID(c *gin.Context) {
	id := c.Param("id")
	var gudang model.Gudang
	if err := config.DB.Preload("UserIDs").First(&gudang, "id = ?", id).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "Gudang tidak ditemukan!", err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(gudang)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Gudang!", encrypted)
}

type UpdateGudangRequest struct {
	Nama      string   `json:"nama"`
	Alamat    string   `json:"alamat"`
	DaerahID  string   `json:"daerah_id"`
	Aktif     bool     `json:"aktif"`
	WilayahID string   `json:"wilayah_id"`
	UserIDs   []string `json:"user_ids"`
}

func UpdateGudang(c *gin.Context) {
	id := c.Param("id")
	var existingGudang model.Gudang

	tx := config.DB.Begin()

	// Ambil gudang berdasarkan ID
	if err := tx.First(&existingGudang, "id = ?", id).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusNotFound, "Gudang tidak ditemukan!", err.Error())
		return
	}

	// Bind request
	var input UpdateGudangRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusBadRequest, "Input tidak valid!", err.Error())
		return
	}

	// Validasi user tidak terdaftar di gudang lain
	for _, userID := range input.UserIDs {
		var count int64
		if err := tx.Model(&model.GudangUser{}).
			Where("user_id = ? AND gudang_id <> ?", userID, existingGudang.ID).
			Count(&count).Error; err != nil {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal validasi user gudang!", err.Error())
			return
		}
		if count > 0 {
			tx.Rollback()
			helper.Error(c, http.StatusBadRequest, "Akun sudah terdaftar pada gudang lain, pilih akun lain!", "User ID: "+userID)
			return
		}
	}

	// Update field gudang saja (bukan seluruh struct)
	updateData := map[string]interface{}{
		"nama":       input.Nama,
		"alamat":     input.Alamat,
		"aktif":      input.Aktif,
		"daerah_id":  uuid.MustParse(input.DaerahID),
		"wilayah_id": uuid.MustParse(input.WilayahID),
	}

	if err := tx.Model(&model.Gudang{}).Where("id = ?", existingGudang.ID).Updates(updateData).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal mengupdate gudang!", err.Error())
		return
	}

	// Hapus semua user lama
	if err := tx.Where("gudang_id = ?", existingGudang.ID).Delete(&model.GudangUser{}).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal menghapus user lama gudang!", err.Error())
		return
	}

	// Tambahkan user baru
	var newGudangUsers []model.GudangUser
	for _, userID := range input.UserIDs {
		newGudangUsers = append(newGudangUsers, model.GudangUser{
			UserID:   uuid.MustParse(userID),
			GudangID: existingGudang.ID,
		})
	}

	if len(newGudangUsers) > 0 {
		if err := tx.Create(&newGudangUsers).Error; err != nil {
			tx.Rollback()
			helper.Error(c, http.StatusInternalServerError, "Gagal menambahkan user baru gudang!", err.Error())
			return
		}
	}

	tx.Commit()

	// Ambil kembali gudang terbaru dengan preload relasi
	if err := config.DB.Preload("UserIDs").First(&existingGudang, "id = ?", existingGudang.ID).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang setelah update!", err.Error())
		return
	}

	// Encrypt & response
	encrypted, err := utils.EncryptAESJSON(existingGudang)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal melakukan encrypt data!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil mengupdate gudang!", encrypted)
}

func DeleteGudang(c *gin.Context) {
	id := c.Param("id")
	tx := config.DB.Begin()
	if err := tx.Where("gudang_id = ?", id).Delete(&model.GudangUser{}).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal menghapus relasi user-gudang!", err.Error())
		return
	}
	if err := tx.Where("id = ?", id).Delete(&model.Gudang{}).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal menghapus gudang!", err.Error())
		return
	}
	tx.Commit()
	helper.Success(c, http.StatusOK, "Gudang dan User Pada Gudang berhasil dihapus!", nil)
}

func GetGudangByUserID(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}
	var gudang model.Gudang
	if err := config.DB.
		Joins("JOIN gudang_users ON gudangs.id = gudang_users.gudang_id").
		Where("gudang_users.user_id = ?", userID).
		Preload("UserIDs").
		Find(&gudang).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "Gudang Tidak Ditemukan Untuk Anda!", err.Error())
		return
	}
	// if !gudang.Aktif {
	// 	helper.Error(c, http.StatusLocked, "Gudang Belum Diaktifkan!", "Gudang Belum Diaktifkan!")
	// 	return
	// }
	encrypted, err := utils.EncryptAESJSON(gudang)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Gudang!", encrypted)
}
func GetGudangMutasi(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		helper.Error(c, http.StatusUnauthorized, "User tidak terautentikasi!", "Token tidak valid")
		return
	}
	var gudang []model.Gudang
	if err := config.DB.
		Joins("JOIN gudang_users ON gudangs.id = gudang_users.gudang_id").
		Where("gudang_users.user_id != ? AND aktif =?  ", userID, true).
		Preload("UserIDs").
		Find(&gudang).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "Gudang Tidak Ditemukan Untuk Anda!", err.Error())
		return
	}
	// if !gudang.Aktif {
	// 	helper.Error(c, http.StatusLocked, "Gudang Belum Diaktifkan!", "Gudang Belum Diaktifkan!")
	// 	return
	// }
	encrypted, err := utils.EncryptAESJSON(gudang)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Gudang!", encrypted)
}
