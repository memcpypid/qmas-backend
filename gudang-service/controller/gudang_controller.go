package controller

import (
	"gudang-service/config"
	"gudang-service/helper"
	"gudang-service/model"
	"gudang-service/utils"
	"net/http"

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

	// Simpan gudang
	gudang := model.Gudang{
		Nama:      input.Nama,
		Alamat:    input.Alamat,
		DaerahID:  uuid.MustParse(input.DaerahID),
		WilayahID: uuid.MustParse(input.WilayahID),
	}
	if err := config.DB.Create(&gudang).Error; err != nil {
		helper.Error(c, 500, "Gagal simpan gudang", err.Error())
		return
	}

	// Simpan relasi user-gudang
	for _, userID := range input.UserIDs {
		config.DB.Create(&model.GudangUser{
			GudangID: gudang.ID,
			UserID:   uuid.MustParse(userID),
		})
	}

	helper.Success(c, http.StatusCreated, "Gudang berhasil dibuat!", input)
}

func GetAllGudang(c *gin.Context) {
	var gudangs []model.Gudang
	if err := config.DB.Preload("UserIDs").Find(&gudangs).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang!", err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(gudangs)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Gudang!", encrypted)
}

func GetGudangByID(c *gin.Context) {
	id := c.Param("id")
	var gudang model.Gudang
	if err := config.DB.Preload("UserIDs").First(&gudang, "id = ?", id).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "Gudang tidak ditemukan!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil mengambil data gudang!", gudang)
}

type UpdateGudangRequest struct {
	Nama      string   `json:"nama"`
	Alamat    string   `json:"alamat"`
	DaerahID  string   `json:"daerah_id"`
	Aktif     bool     `json:"aktif"`
	WilayahID string   `json:"wilayah_id"`
	UserIDs   []string `json:"user_ids"` // ini harus array of string
}

func UpdateGudang(c *gin.Context) {
	id := c.Param("id")

	var existingGudang model.Gudang
	if err := config.DB.Preload("UserIDs").First(&existingGudang, "id = ?", id).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "Gudang tidak ditemukan!", err.Error())
		return
	}

	var input UpdateGudangRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		helper.Error(c, http.StatusBadRequest, "Input tidak valid!", err.Error())
		return
	}

	// Update field biasa
	existingGudang.Nama = input.Nama
	existingGudang.Alamat = input.Alamat
	existingGudang.Aktif = input.Aktif
	existingGudang.DaerahID = uuid.MustParse(input.DaerahID)
	existingGudang.WilayahID = uuid.MustParse(input.WilayahID)

	// Update relasi user_ids
	var gudangUsers []model.GudangUser
	for _, userID := range input.UserIDs {
		gudangUsers = append(gudangUsers, model.GudangUser{
			UserID:   uuid.MustParse(userID),
			GudangID: existingGudang.ID,
		})
	}

	// 1. Hapus semua relasi lama secara permanen
	err := config.DB.Unscoped().Where("gudang_id = ?", existingGudang.ID).Delete(&model.GudangUser{}).Error
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menghapus user lama gudang!", err.Error())
		return
	}

	// 2. Insert relasi baru
	err = config.DB.Create(&gudangUsers).Error
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menambahkan user baru gudang!", err.Error())
		return
	}
	// Simpan update lainnya
	if err := config.DB.Save(&existingGudang).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal mengupdate gudang!", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Gudang berhasil diperbarui!", existingGudang)
}

func DeleteGudang(c *gin.Context) {
	id := c.Param("id")

	tx := config.DB.Begin()

	// Hapus relasi user-gudang terlebih dahulu
	if err := tx.Where("gudang_id = ?", id).Delete(&model.GudangUser{}).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal menghapus relasi user-gudang!", err.Error())
		return
	}

	// Hapus gudang
	if err := tx.Where("id = ?", id).Delete(&model.Gudang{}).Error; err != nil {
		tx.Rollback()
		helper.Error(c, http.StatusInternalServerError, "Gagal menghapus gudang!", err.Error())
		return
	}

	tx.Commit()
	helper.Success(c, http.StatusOK, "Gudang dan User Pada Gudang berhasil dihapus!", nil)
}
