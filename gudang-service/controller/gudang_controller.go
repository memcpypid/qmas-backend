package controller

import (
	"gudang-service/config"
	"gudang-service/model"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateGudang(c *gin.Context) {
	var gudang model.Gudang
	if err := c.ShouldBindJSON(&gudang); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	gudang.ID = uuid.New()

	if err := config.DB.Create(&gudang).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat gudang"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status_code": http.StatusCreated, "data": gudang})
}

func GetAllGudang(c *gin.Context) {
	var gudangs []model.Gudang
	if err := config.DB.Preload("UserIDs").Find(&gudangs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data"})
		return
	}
	c.JSON(http.StatusOK, gudangs)
}

func GetGudangByID(c *gin.Context) {
	id := c.Param("id")
	var gudang model.Gudang
	if err := config.DB.Preload("UserIDs").First(&gudang, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gudang)
}

func UpdateGudang(c *gin.Context) {
	id := c.Param("id")
	var gudang model.Gudang
	if err := config.DB.First(&gudang, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Gudang tidak ditemukan"})
		return
	}

	var input model.Gudang
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	gudang.Nama = input.Nama
	gudang.Alamat = input.Alamat
	gudang.DaerahID = input.DaerahID
	gudang.WilayahID = input.WilayahID
	gudang.UserIDs = input.UserIDs

	if err := config.DB.Save(&gudang).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate gudang"})
		return
	}

	c.JSON(http.StatusOK, gudang)
}

func DeleteGudang(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&model.Gudang{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus gudang"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Gudang berhasil dihapus"})
}
