package controller

import (
	"net/http"
	"stok-service/config"
	"stok-service/helper"
	"stok-service/model"
	"stok-service/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateStok(c *gin.Context) {
	var input model.StokGudang
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
		return
	}
	input.ID = uuid.New()
	if err := config.DB.Create(&input).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Membuat Stok Baru!", err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(input)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}

	helper.Success(c, http.StatusCreated, "Berhasil Membuat Stok baru", encrypted)
}
func GetAllStok(c *gin.Context) {
	var stok []model.StokGudang
	if err := config.DB.Find(&stok).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Mengambil Data Stok !", err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(stok)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}

	helper.Success(c, http.StatusCreated, "Berhasil Mengambil Data Stok!", encrypted)
}

func GetStokByID(c *gin.Context) {
	id := c.Param("id")
	var stok model.StokGudang
	if err := config.DB.First(&stok, "id = ?", id).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "Data Stok Tidak Ditemukan!", err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(stok)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}

	helper.Success(c, http.StatusCreated, "Berhasil Mengambil Data Stok!", encrypted)
}

func UpdateStok(c *gin.Context) {
	id := c.Param("id")
	var stok model.StokGudang

	if err := config.DB.First(&stok, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stok tidak ditemukan"})
		return
	}

	var input model.StokGudang
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
		return
	}

	stok.Jumlah = input.Jumlah
	stok.JumlahRusak = input.JumlahRusak
	stok.MinimumStok = input.MinimumStok
	stok.MaximumStok = input.MaximumStok
	stok.IsAktif = input.IsAktif
	stok.UpdatedBy = input.UpdatedBy

	if err := config.DB.Save(&stok).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Perbarui Data Stok!", err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(stok)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}

	helper.Success(c, http.StatusCreated, "Berhasil Memperbarui Data Stok!", encrypted)
}

func DeleteStok(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&model.StokGudang{}, "id = ?", id).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Menghapus Stok!", err.Error())
		return
	}
	helper.Success(c, http.StatusCreated, "Berhasil Menghapus Data Stok!", nil)
}
